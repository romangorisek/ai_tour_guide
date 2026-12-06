# Stateless JWT access tokens, stored refresh tokens

The backend checks every API request without a database read: the access token is a signed JWT (15 minutes) carrying the Traveler's ID. Only the refresh token (30 days) is stored, as a hash in `refresh_tokens`, and each refresh replaces it with a new one. Sign In, refresh and Sign Out are the only requests that touch that table. We chose this so normal requests stay sessionless, while Sign Out still ends a device's sign-in on the server and a stolen refresh token can be revoked. The cost is that a signed-out or revoked device keeps working until its access token expires, for at most 15 minutes.

## Considered Options

- **Opaque access and refresh tokens, both stored in a `sessions` table**: the original plan. Every request needed a database read to check its token.
- **Both tokens as JWTs, nothing stored**: fully stateless, but Sign Out only deletes tokens on the phone, a copied refresh token stays valid for 30 days, and theft can't be detected.
