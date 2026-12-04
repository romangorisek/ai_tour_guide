# AI calls run on the device

While Travelers bring their own AI key (ADR-0001), the app calls the AI Provider directly from the phone. The key is kept in the phone's secure storage (iOS Keychain or Android Keystore) and never reaches our backend. The backend only stores finished Captures. We chose this so we never hold other people's API keys. The cost is that Identification prompts and provider logic live in the Vue app, so changing them needs an app release, and a Traveler has to connect their AI on each device. This is expected to be redone completely when we move to self-hosted models.

## Considered Options

- **Backend calls the AI Provider with an encrypted stored key**: keeps the AI logic on the server, but makes us hold Travelers' keys.
- **Phone sends the key with each request; the backend uses it without storing it**: keeps the logic on the server, but the key still passes through our server on every call.
