import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { configureAuth, refreshTokens, request, type Tokens } from "./client";

function json(
  status: number,
  body: unknown,
  type = "application/json",
): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": type },
  });
}

function problem(
  status: number,
  type: string,
  title = "Something happened.",
): Response {
  return json(status, { type, title, status }, "application/problem+json");
}

/** A fake API: answers 401 to any token but `accessToken`, else calls `ok`. */
function fakeApi(ok: () => Response = () => json(200, { status: "ok" })) {
  const fetch = vi.fn(async (_url: string, init?: RequestInit) => {
    const auth = new Headers(init?.headers).get("Authorization");
    return auth === `Bearer ${session.accessToken}`
      ? ok()
      : problem(401, "unauthorized");
  });
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

let session: Tokens;
let hooks: {
  getAccessToken: () => string | null;
  refresh: ReturnType<typeof vi.fn<() => Promise<Tokens | null>>>;
  onTokensChanged: ReturnType<typeof vi.fn<(tokens: Tokens) => void>>;
  onSignedOut: ReturnType<typeof vi.fn<() => void>>;
};

beforeEach(() => {
  session = { accessToken: "fresh", refreshToken: "r1" };
  let current: string | null = "stale";
  hooks = {
    getAccessToken: () => current,
    refresh: vi.fn(async () => session),
    onTokensChanged: vi.fn((tokens: Tokens) => {
      current = tokens.accessToken;
    }),
    onSignedOut: vi.fn(() => {
      current = null;
    }),
  };
  configureAuth(hooks);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

// No page sends several requests at once yet, so no Playwright flow can cover
// these. Refreshing twice with one token would sign the Traveler out (ADR-0007).
describe("request on 401", () => {
  it("shares one refresh between concurrent 401s", async () => {
    let finishRefresh!: () => void;
    hooks.refresh.mockImplementation(
      () => new Promise((resolve) => (finishRefresh = () => resolve(session))),
    );
    const fetch = fakeApi();

    const all = Promise.all([request("/a"), request("/b"), request("/c")]);
    await vi.waitFor(() => expect(hooks.refresh).toHaveBeenCalled());
    finishRefresh();

    await expect(all).resolves.toHaveLength(3);
    expect(hooks.refresh).toHaveBeenCalledOnce();
    expect(hooks.onTokensChanged).toHaveBeenCalledOnce();
    expect(fetch).toHaveBeenCalledTimes(6);
  });

  it("starts a new refresh for a 401 after the previous refresh finished", async () => {
    fakeApi();
    await request("/a");

    session = { accessToken: "fresher", refreshToken: "r2" };
    await request("/b");

    expect(hooks.refresh).toHaveBeenCalledTimes(2);
  });

  it("retries without refreshing when the token changed while the request was in flight", async () => {
    let answerSlow!: (res: Response) => void;
    const fetch = vi.fn(async (url: string, init?: RequestInit) => {
      const auth = new Headers(init?.headers).get("Authorization");
      if (auth === `Bearer ${session.accessToken}`)
        return json(200, { status: "ok" });
      if (url.endsWith("/slow"))
        return new Promise<Response>((resolve) => (answerSlow = resolve));
      return problem(401, "unauthorized");
    });
    vi.stubGlobal("fetch", fetch);

    const slow = request("/slow");
    await vi.waitFor(() => expect(answerSlow).toBeDefined());
    await request("/fast"); // refreshes while /slow is still waiting
    answerSlow(problem(401, "unauthorized"));

    await expect(slow).resolves.toEqual({ status: "ok" });
    expect(hooks.refresh).toHaveBeenCalledOnce();
  });

  it("neither refreshes nor retries when signed out while the request was in flight", async () => {
    const fetch = vi.fn(async () => {
      hooks.onSignedOut();
      return problem(401, "unauthorized");
    });
    vi.stubGlobal("fetch", fetch);

    await expect(request("/health")).rejects.toMatchObject({
      type: "unauthorized",
    });
    expect(hooks.refresh).not.toHaveBeenCalled();
    expect(fetch).toHaveBeenCalledOnce();
    expect(hooks.onSignedOut).toHaveBeenCalledOnce();
  });

  it("shares the refresh with a caller that asks for one directly", async () => {
    let finishRefresh!: () => void;
    hooks.refresh.mockImplementation(
      () => new Promise((resolve) => (finishRefresh = () => resolve(session))),
    );
    fakeApi();

    const viaRequest = request("/a");
    await vi.waitFor(() => expect(hooks.refresh).toHaveBeenCalled());
    const direct = refreshTokens();
    finishRefresh();

    await expect(direct).resolves.toEqual(session);
    await expect(viaRequest).resolves.toEqual({ status: "ok" });
    expect(hooks.refresh).toHaveBeenCalledOnce();
  });
});
