// The fetch wrapper for the Go API. It knows nothing about Pinia: main.ts
// wires it to the traveler store with configureAuth.
import type { components } from "./schema";

export type Problem = components["schemas"]["Problem"];

export interface Tokens {
  accessToken: string;
  refreshToken: string;
}

export interface AuthHooks {
  /** The current access token, or null when signed out. */
  getAccessToken: () => string | null;
  /** Exchanges the refresh token for new tokens; null or a throw means it failed. */
  refresh: () => Promise<Tokens | null>;
  /** Called with the tokens a successful refresh returned. */
  onTokensChanged: (tokens: Tokens) => void;
  /** Called when the session can't be renewed. */
  onSignedOut: () => void;
}

/**
 * A failed API call. `type` is the RFC 9457 problem type and the i18n key of
 * the message shown to the Traveler. Failures that aren't problem responses
 * get `unexpected-response`, and failures to reach the API `network-error`.
 */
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
  /** Sent as JSON, or as is when it is FormData. */
  body?: unknown;
  signal?: AbortSignal;
}

const baseUrl: string = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

let auth: AuthHooks | null = null;
let refreshing: Promise<boolean> | null = null;

export function configureAuth(hooks: AuthHooks): void {
  auth = hooks;
  refreshing = null;
}

/**
 * Calls the API and returns the parsed JSON body (undefined for 204). On a 401
 * for a request that carried an access token, it waits on one shared refresh,
 * retries once, and calls onSignedOut if the session can't be renewed.
 */
export async function request<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const token = auth?.getAccessToken() ?? null;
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

/** Runs one refresh for all concurrent callers; resolves to whether it worked. */
function refreshOnce(hooks: AuthHooks): Promise<boolean> {
  refreshing ??= (async () => {
    let tokens: Tokens | null = null;
    try {
      tokens = await hooks.refresh();
    } catch {
      tokens = null;
    }
    if (tokens) {
      hooks.onTokensChanged(tokens);
    } else {
      hooks.onSignedOut();
    }
    return tokens !== null;
  })().finally(() => {
    refreshing = null;
  });
  return refreshing;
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
  let body: BodyInit | undefined;
  if (options.body instanceof FormData) {
    body = options.body;
  } else if (options.body !== undefined) {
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
      // Not valid JSON: fall through to unexpected-response.
    }
  }
  return new ApiError({
    type: "unexpected-response",
    title: `Unexpected response from the server (${res.status}).`,
    status: res.status,
  });
}
