# Travelers bring their own AI key

At launch, every AI call is paid for by the Traveler, using an API key from their own AI provider account. The app has no AI budget of its own, and a Traveler without a key can't use it. We chose this to launch with zero AI running costs. Later we plan to switch to the app paying, by running AI models ourselves; at that point a key becomes optional instead of required.

## Considered Options

- **Sign in with an existing Claude, Gemini or ChatGPT subscription**: rejected. Anthropic and Google forbid third-party apps from using consumer subscriptions, and OpenAI's "Sign in with ChatGPT" is only open to selected partners (checked December 2026).
- **App pays through a hosted AI provider, with a free allowance**: rejected for launch because of running costs; superseded by the self-hosted plan.
