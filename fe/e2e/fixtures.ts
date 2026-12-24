import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { createServer, type AddressInfo } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { DatabaseSync } from "node:sqlite";
import { test as base, expect } from "@playwright/test";
import { apiBinary } from "./buildApi";

export { expect };

export interface TestOptions {
  /** SQL file in e2e/ that fills the test's database, set with `test.use`. */
  seed: string | null;
  /** Point the API at an SMTP server that refuses connections. */
  emailFails: boolean;
}

interface Fixtures {
  /** The real Go API on its own fresh database, one per test. */
  api: {
    url: string;
    /** The Verification Link in the newest email to `email`, read from the API's log. */
    verificationLink: (email: string) => Promise<string>;
  };
}

async function freePort(): Promise<number> {
  const server = createServer().listen(0, "127.0.0.1");
  await once(server, "listening");
  const { port } = server.address() as AddressInfo;
  server.close();
  await once(server, "close");
  return port;
}

async function isHealthy(url: string): Promise<boolean> {
  try {
    return (await fetch(`${url}/health`)).ok;
  } catch {
    return false;
  }
}

export const test = base.extend<TestOptions & Fixtures>({
  seed: [null, { option: true }],
  emailFails: [false, { option: true }],

  api: async ({ seed, emailFails, baseURL }, use, testInfo) => {
    const dir = await mkdtemp(join(tmpdir(), "ai-tour-guide-e2e-"));
    const dbPath = join(dir, "app.db");
    const port = await freePort();
    const url = `http://127.0.0.1:${port}`;

    let logs = "";
    const server = spawn(apiBinary, ["serve"], {
      env: {
        APP_ENV: "dev", // migrates the new database on startup
        ADDR: `127.0.0.1:${port}`,
        DB_PATH: dbPath,
        JWT_SECRET: "e2e-only-secret-e2e-only-secret-",
        // Links go through the app's /api route below, like behind nginx.
        PUBLIC_URL: `${baseURL}/api`,
        // Without SMTP_URL, emails are only logged, and verificationLink reads them there.
        ...(emailFails && { SMTP_URL: "smtp://127.0.0.1:1" }),
      },
    });
    server.stdout.on("data", (chunk) => (logs += chunk));
    server.stderr.on("data", (chunk) => (logs += chunk));
    const exited = once(server, "exit");

    try {
      await expect
        .poll(() => isHealthy(url), {
          message: "API starts",
          intervals: [20, 50, 100],
        })
        .toBe(true);
      if (seed !== null) {
        const db = new DatabaseSync(dbPath);
        db.exec(await readFile(join(testInfo.project.testDir, seed), "utf8"));
        db.close();
      }
      const verificationLink = async (email: string): Promise<string> => {
        const pattern = /https?:\/\/\S+?\/verification-links\/[\w-]+/;
        let link: string | undefined;
        await expect
          .poll(
            () =>
              (link = logs
                .split("\n")
                .filter((line) => line.includes(`to=${email} `))
                .map((line) => pattern.exec(line)?.[0])
                .filter((match) => match !== undefined)
                .pop()),
            { message: `an email to ${email}` },
          )
          .toBeDefined();
        return link!;
      };
      await use({ url, verificationLink });
    } finally {
      server.kill();
      await exited;
      await rm(dir, { recursive: true, force: true });
      if (testInfo.status !== testInfo.expectedStatus) {
        await testInfo.attach("api.log", { body: logs });
      }
    }
  },

  context: async ({ context, api, baseURL }, use) => {
    // Third-party services are always faked, so a request nobody faked fails
    // instead of reaching the real service.
    await context.route(
      (url) => url.origin !== baseURL,
      (route) => route.abort(),
    );
    // Playwright reports these responses under api.url, so waitForResponse with
    // an /api path never matches. Use page.route with fallback() instead.
    await context.route(`${baseURL}/api/**`, (route) => {
      const { pathname, search } = new URL(route.request().url());
      return route.continue({
        url: api.url + pathname.replace(/^\/api/, "") + search,
      });
    });
    await use(context);
  },
});
