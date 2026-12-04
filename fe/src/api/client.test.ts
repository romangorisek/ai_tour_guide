import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError, configureAuth, request, type Tokens } from "./client";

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

describe("request", () => {
  it("sends the access token and returns the parsed body", async () => {
    session.accessToken = "stale";
    const fetch = fakeApi();

    await expect(request("/health")).resolves.toEqual({ status: "ok" });
    expect(fetch).toHaveBeenCalledOnce();
    expect(fetch.mock.calls[0]![0]).toMatch(/\/health$/);
  });

  it("sends a JSON body", async () => {
    session.accessToken = "stale";
    const fetch = fakeApi(() => json(201, { id: 1 }));

    await request("/captures", { method: "POST", body: { note: "hi" } });
    const init = fetch.mock.calls[0]![1]!;
    expect(init.method).toBe("POST");
    expect(init.body).toBe('{"note":"hi"}');
    expect(new Headers(init.headers).get("Content-Type")).toBe(
      "application/json",
    );
  });

  it("returns undefined for 204 No Content", async () => {
    session.accessToken = "stale";
    fakeApi(() => new Response(null, { status: 204 }));

    await expect(
      request("/sessions/current", { method: "DELETE" }),
    ).resolves.toBeUndefined();
  });

  it("turns a problem response into an ApiError", async () => {
    session.accessToken = "stale";
    fakeApi(() =>
      json(
        404,
        {
          type: "sight-not-found",
          title: "No such Sight.",
          status: 404,
          detail: "id 7",
        },
        "application/problem+json",
      ),
    );

    const err = await request("/sights/7").catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({
      type: "sight-not-found",
      title: "No such Sight.",
      status: 404,
      detail: "id 7",
    });
  });

  it("turns a response that is not a problem into an unexpected-response ApiError", async () => {
    session.accessToken = "stale";
    fakeApi(() => new Response("<html>Bad Gateway</html>", { status: 502 }));

    await expect(request("/health")).rejects.toMatchObject({
      type: "unexpected-response",
      status: 502,
    });
  });

  it("turns a network failure into a network-error ApiError", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => {
        throw new TypeError("Failed to fetch");
      }),
    );

    await expect(request("/health")).rejects.toMatchObject({
      type: "network-error",
      status: 0,
    });
  });
});

describe("request on 401", () => {
  it("refreshes, reports the new tokens and retries once with the new access token", async () => {
    const fetch = fakeApi();

    await expect(request("/health")).resolves.toEqual({ status: "ok" });
    expect(hooks.refresh).toHaveBeenCalledOnce();
    expect(hooks.onTokensChanged).toHaveBeenCalledWith(session);
    expect(fetch).toHaveBeenCalledTimes(2);
    expect(hooks.onSignedOut).not.toHaveBeenCalled();
  });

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

  it("signs out once and rejects every waiting request when the refresh fails", async () => {
    hooks.refresh.mockResolvedValue(null);
    const fetch = fakeApi();

    const results = await Promise.allSettled([request("/a"), request("/b")]);
    expect(results.map((r) => r.status)).toEqual(["rejected", "rejected"]);
    expect(results[0]).toMatchObject({
      reason: { type: "unauthorized", status: 401 },
    });
    expect(hooks.refresh).toHaveBeenCalledOnce();
    expect(hooks.onSignedOut).toHaveBeenCalledOnce();
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it("treats a refresh that throws as failed", async () => {
    hooks.refresh.mockRejectedValue(new Error("offline"));
    fakeApi();

    await expect(request("/health")).rejects.toMatchObject({
      type: "unauthorized",
    });
    expect(hooks.onSignedOut).toHaveBeenCalledOnce();
  });

  it("does not loop when the retried request is rejected again", async () => {
    const fetch = vi.fn(async () => problem(401, "unauthorized"));
    vi.stubGlobal("fetch", fetch);

    await expect(request("/health")).rejects.toMatchObject({
      type: "unauthorized",
    });
    expect(hooks.refresh).toHaveBeenCalledOnce();
    expect(fetch).toHaveBeenCalledTimes(2);
    expect(hooks.onSignedOut).toHaveBeenCalledOnce();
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

  it("does not refresh a 401 for a request sent without an access token", async () => {
    hooks.getAccessToken = () => null;
    configureAuth(hooks);
    const fetch = fakeApi();

    await expect(
      request("/sessions", { method: "POST", body: {} }),
    ).rejects.toMatchObject({
      status: 401,
    });
    expect(hooks.refresh).not.toHaveBeenCalled();
    expect(hooks.onSignedOut).not.toHaveBeenCalled();
    expect(fetch).toHaveBeenCalledOnce();
  });
});
