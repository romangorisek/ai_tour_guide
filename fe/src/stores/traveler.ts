import { defineStore } from "pinia";
import { computed, ref } from "vue";
import { ApiError, request, type Tokens } from "@/api/client";
import type { components } from "@/api/schema";
import { useGuideLanguageStore } from "./guideLanguage";

type Traveler = components["schemas"]["Traveler"];

// "Token" is not a glossary term: access and refresh tokens are the auth
// mechanism of ADR-0007. localStorage for now; moving the refresh token to
// secure storage is its own issue.
const refreshTokenKey = "refreshToken";

function deviceGuideLanguage(): string {
  const primary = navigator.language.split("-")[0]?.toLowerCase() ?? "";
  return /^[a-z]{2,3}$/.test(primary) ? primary : "en";
}

export const useTravelerStore = defineStore("traveler", () => {
  // Only in memory, so the access token never outlives the app.
  const accessToken = ref<string | null>(null);
  const email = ref<string | null>(null);
  const isVerified = ref(false);
  const isSignedIn = computed(() => accessToken.value !== null);
  let restoring: Promise<void> | null = null;

  function setTokens(tokens: Tokens): void {
    accessToken.value = tokens.accessToken;
    localStorage.setItem(refreshTokenKey, tokens.refreshToken);
  }

  function clear(): void {
    accessToken.value = null;
    email.value = null;
    isVerified.value = false;
    localStorage.removeItem(refreshTokenKey);
  }

  async function readTraveler(): Promise<void> {
    const traveler = await request<Traveler>("/travelers/me");
    email.value = traveler.email;
    isVerified.value = traveler.verified;
    useGuideLanguageStore().setGuideLanguage(traveler.guideLanguage);
  }

  // For configureAuth: the client stores the tokens itself through onTokensChanged.
  async function fetchRefreshedTokens(): Promise<Tokens | null> {
    const refreshToken = localStorage.getItem(refreshTokenKey);
    if (refreshToken === null) {
      return null;
    }
    return request<Tokens>("/tokens/refresh", {
      method: "POST",
      body: { refreshToken },
      auth: false,
    });
  }

  async function signInWithTokens(tokens: Tokens): Promise<void> {
    setTokens(tokens);
    try {
      await readTraveler();
    } catch (err) {
      // Half signed in would show Home with no Traveler: stay signed out
      // instead. The refresh token just stored has replaced the old one, so
      // keep it unless the API rejected it, or the next launch can't sign in.
      if (err instanceof ApiError && err.status === 401) {
        clear();
      } else {
        accessToken.value = null;
        email.value = null;
      }
      throw err;
    }
  }

  async function signUp(address: string, password: string): Promise<void> {
    await signInWithTokens(
      await request<Tokens>("/travelers", {
        method: "POST",
        body: {
          email: address,
          password,
          guideLanguage: deviceGuideLanguage(),
        },
        auth: false,
      }),
    );
  }

  async function signIn(address: string, password: string): Promise<void> {
    await signInWithTokens(
      await request<Tokens>("/tokens", {
        method: "POST",
        body: { email: address, password },
        auth: false,
      }),
    );
  }

  async function signOut(): Promise<void> {
    const refreshToken = localStorage.getItem(refreshTokenKey);
    clear();
    if (refreshToken === null) {
      return;
    }
    try {
      await request("/tokens/current", {
        method: "DELETE",
        body: { refreshToken },
        auth: false,
      });
    } catch {
      // The device is signed out either way; the server's chain expires on its own.
    }
  }

  async function sendVerificationLink(): Promise<void> {
    await request("/verification-links", { method: "POST" });
  }

  // The access token says whether the Traveler is Verified, so seeing a
  // Verify Email done in the browser takes new tokens, not only a reread.
  async function refreshVerified(): Promise<void> {
    let tokens: Tokens | null;
    try {
      tokens = await fetchRefreshedTokens();
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        clear();
        return;
      }
      throw err;
    }
    if (tokens === null) {
      clear();
      return;
    }
    setTokens(tokens);
    await readTraveler();
  }

  // Runs once at startup, before the router decides where to go.
  function restore(): Promise<void> {
    restoring ??= (async () => {
      try {
        const tokens = await fetchRefreshedTokens();
        if (tokens !== null) {
          await signInWithTokens(tokens);
        }
      } catch (err) {
        // Offline at startup keeps the refresh token for the next launch.
        if (err instanceof ApiError && err.status === 401) {
          clear();
        }
      }
    })();
    return restoring;
  }

  return {
    accessToken,
    email,
    isVerified,
    isSignedIn,
    setTokens,
    clear,
    fetchRefreshedTokens,
    signUp,
    signIn,
    signOut,
    sendVerificationLink,
    refreshVerified,
    restore,
  };
});
