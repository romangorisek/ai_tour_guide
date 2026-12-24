import type { components } from "./schema";

export type Problem = components["schemas"]["Problem"];

export type Tokens = components["schemas"]["TokenPair"];

export interface AuthHooks {
  getAccessToken: () => string | null;
  // Both null and a throw mean the refresh failed.
  refresh: () => Promise<Tokens | null>;
  onTokensChanged: (tokens: Tokens) => void;
  onSignedOut: () => void;
}

// `type` doubles as the i18n key of the message shown to the Traveler.
export class ApiError extends Error {
  readonly type: string;
  readonly title: string;
  readonly status: number;
  readonly detail?: string;

  constructor(p: Problem) {
    super(p.detail ? `${p.title} ${p.detail}` : p.title);
    this.name = "ApiError";
    this.type = p.type;
    this.title = p.title;
    this.status = p.status;
    this.detail = p.detail;
  }
}

export interface RequestOptions {
  method?: string;
  body?: unknown;
  signal?: AbortSignal;
  // false for the Sign In, Sign Up and token calls: a 401 from them must not
  // start a refresh, which could end up waiting on itself.
  auth?: boolean;
}

const baseUrl: string = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

let auth: AuthHooks | null = null;
let refreshing: Promise<Tokens | null> | null = null;

export function configureAuth(hooks: AuthHooks): void {
  auth = hooks;
  refreshing = null;
}

export async function request<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const token =
    options.auth === false ? null : (auth?.getAccessToken() ?? null);
  let res = await send(path, options, token);

  if (res.status === 401 && token !== null && auth !== null) {
    // A token that changed while this request was in flight was already
    // refreshed by another caller: retry with it instead of refreshing again.
    // No token at all means the Traveler was signed out meanwhile.
    const current = auth.getAccessToken();
    if (current === null || (current === token && !(await refreshOnce(auth)))) {
      throw await toApiError(res);
    }
    res = await send(path, options, auth.getAccessToken());
    if (res.status === 401) {
      auth.onSignedOut();
    }
  }

  if (!res.ok) {
    throw await toApiError(res);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

// Shared by every caller, 401s and direct ones alike, so they don't each spend
// the rotating refresh token: the second would sign the Traveler out
// (ADR-0007). Throws what the refresh threw, such as a network error.
export function refreshTokens(): Promise<Tokens | null> {
  const hooks = auth;
  if (hooks === null) {
    return Promise.resolve(null);
  }
  refreshing ??= hooks
    .refresh()
    .then((tokens) => {
      if (tokens) {
        hooks.onTokensChanged(tokens);
      }
      return tokens;
    })
    .finally(() => {
      refreshing = null;
    });
  return refreshing;
}

async function refreshOnce(hooks: AuthHooks): Promise<boolean> {
  let tokens: Tokens | null = null;
  try {
    tokens = await refreshTokens();
  } catch {
    tokens = null;
  }
  if (tokens === null) {
    hooks.onSignedOut();
  }
  return tokens !== null;
}

async function send(
  path: string,
  options: RequestOptions,
  token: string | null,
): Promise<Response> {
  const headers = new Headers({ Accept: "application/json" });
  if (token !== null) {
    headers.set("Authorization", `Bearer ${token}`);
  }
  let body: string | undefined;
  if (options.body !== undefined) {
    headers.set("Content-Type", "application/json");
    body = JSON.stringify(options.body);
  }

  try {
    return await fetch(baseUrl + path, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: options.signal,
    });
  } catch (err) {
    if (err instanceof DOMException && err.name === "AbortError") {
      throw err;
    }
    throw new ApiError({
      type: "network-error",
      title: "Could not reach the server.",
      status: 0,
    });
  }
}

async function toApiError(res: Response): Promise<ApiError> {
  if (res.headers.get("Content-Type")?.startsWith("application/problem+json")) {
    try {
      const p = (await res.json()) as Partial<Problem>;
      if (typeof p.type === "string" && typeof p.title === "string") {
        return new ApiError({
          type: p.type,
          title: p.title,
          status: res.status,
          detail: p.detail,
        });
      }
    } catch {
      // Ignored on purpose: a malformed problem body is an unexpected response.
    }
  }
  return new ApiError({
    type: "unexpected-response",
    title: `Unexpected response from the server (${res.status}).`,
    status: res.status,
  });
}
