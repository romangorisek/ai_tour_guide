import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";

// Ana has already signed up.
test.use({ seed: "traveler.sql" });

async function submit(
  page: Page,
  button: string,
  email: string,
  password: string,
): Promise<void> {
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: button }).click();
}

async function expectSignIn(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { name: "Sign In" })).toBeVisible();
}

async function expectHome(page: Page, email: string): Promise<void> {
  await expect(page.getByText(`Signed in as ${email}`)).toBeVisible();
}

test("a new Traveler signs up, lands on Home and stays signed in after a reload", async ({
  page,
}) => {
  await page.goto("/");
  await expectSignIn(page);
  await page.getByRole("link", { name: "New here? Sign Up" }).click();
  await expect(page.getByRole("heading", { name: "Sign Up" })).toBeVisible();

  await submit(page, "Sign Up", "bob@example.com", "secret");
  await expectHome(page, "bob@example.com");

  await page.reload();
  await expectHome(page, "bob@example.com");
});

test("a Traveler signs in, then signs out and can't reach Home", async ({
  page,
}) => {
  await page.goto("/");
  await submit(page, "Sign In", "ana@example.com", "password");
  await expectHome(page, "ana@example.com");

  await page.goto("/#/sign-in");
  await expectHome(page, "ana@example.com");

  await page.getByRole("button", { name: "Sign Out" }).click();
  await expectSignIn(page);

  await page.goto("/#/");
  await page.reload();
  await expectSignIn(page);
});

test("Sign In with a wrong password shows an error", async ({ page }) => {
  await page.goto("/");
  await submit(page, "Sign In", "ana@example.com", "wrong");
  await expect(page.getByRole("alert")).toHaveText(
    "The email or password is wrong.",
  );
});

test("Sign Up with an email already used shows an error", async ({ page }) => {
  await page.goto("/#/sign-up");
  await submit(page, "Sign Up", "ana@example.com", "password");
  await expect(page.getByRole("alert")).toHaveText(
    "This email is already signed up. Sign In instead.",
  );
});

test("Sign In without a connection shows an error", async ({ page }) => {
  await page.goto("/");
  await page.route("**/api/**", (route) => route.abort());
  await submit(page, "Sign In", "ana@example.com", "password");
  await expect(page.getByRole("alert")).toHaveText(
    "Could not reach the server. Check your connection.",
  );
});

test("being offline at startup keeps the Traveler signed in for the next launch", async ({
  page,
}) => {
  await page.goto("/");
  await submit(page, "Sign In", "ana@example.com", "password");
  await expectHome(page, "ana@example.com");

  // The refresh at startup succeeds, then the connection drops.
  await page.route("**/api/travelers/me", (route) => route.abort());
  await page.reload();
  await expectSignIn(page);

  await page.unroute("**/api/travelers/me");
  await page.reload();
  await expectHome(page, "ana@example.com");
});

// The API really rejects the replaced tokens, as it does expired ones.
test("a rejected access token is refreshed without the Traveler noticing", async ({
  page,
  api,
}) => {
  await page.route("**/api/tokens", async (route) => {
    const response = await route.fetch({ url: `${api.url}/tokens` });
    const tokens = await response.json();
    await route.fulfill({ response, json: { ...tokens, accessToken: "old" } });
  });
  // Without this count, the test would also pass if the token was never rejected.
  let refreshes = 0;
  await page.route("**/api/tokens/refresh", (route) => {
    refreshes++;
    return route.fallback();
  });

  await page.goto("/");
  await submit(page, "Sign In", "ana@example.com", "password");

  await expectHome(page, "ana@example.com");
  expect(refreshes).toBe(1);
});

test("a Traveler whose tokens are all rejected has to sign in again", async ({
  page,
}) => {
  await page.route("**/api/tokens", (route) =>
    route.fulfill({
      status: 201,
      json: { accessToken: "old", refreshToken: "old" },
    }),
  );

  await page.goto("/");
  await submit(page, "Sign In", "ana@example.com", "password");

  await expect(page.getByRole("alert")).toHaveText("Sign In to continue.");
  await expectSignIn(page);
});

test.describe("on a Slovenian device", () => {
  test.use({ locale: "sl-SI" });

  test("Sign Up makes Slovenian the Guide Language", async ({ page }) => {
    await page.goto("/#/sign-up");
    await submit(page, "Sign Up", "bob@example.com", "secret");
    await expect(
      page.getByText("Prijavljeni kot bob@example.com"),
    ).toBeVisible();
  });
});

test.describe("on a device in a language without app text", () => {
  test.use({ locale: "ja-JP" });

  test("the app falls back to English", async ({ page }) => {
    await page.goto("/#/sign-up");
    await submit(page, "Sign Up", "bob@example.com", "secret");
    await expectHome(page, "bob@example.com");
  });
});
