import { defineConfig, devices } from "@playwright/test";
import type { TestOptions } from "./e2e/fixtures";

const port = 4273;

export default defineConfig<TestOptions>({
  testDir: "e2e",
  outputDir: "e2e/.out/results",
  globalSetup: "./e2e/buildApi.ts",
  fullyParallel: true,
  timeout: 10_000,
  forbidOnly: !!process.env.CI,
  reporter: "list",
  use: {
    ...devices["Pixel 7"],
    baseURL: `http://127.0.0.1:${port}`,
    locale: "en-US",
    trace: "retain-on-failure",
  },
  webServer: {
    // Its own outDir, so a test build never ends up in the native apps through dist/.
    command: `npx vite build --outDir e2e/.out/web --emptyOutDir && npx vite preview --outDir e2e/.out/web --host 127.0.0.1 --port ${port} --strictPort`,
    // Same origin, as behind nginx. The fixture sends /api to the test's own API.
    env: { VITE_API_URL: "/api" },
    port,
    reuseExistingServer: false,
  },
});
