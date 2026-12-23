# Sights are matched by Wikidata ID, then by an AI-generated slug

> **Renamed:** a *Description* is now called an **Insight** (see `GLOSSARY.md`). This ADR keeps the term used when it was written.

Shared Sights and cached Descriptions (ADR-0003) only work if different Captures of the same thing resolve to the same Sight. Identification therefore asks the AI for two identifiers. The first is a Wikidata ID, which we check against Wikidata's public API. The second is an English slug in the fixed format `<english-name>-<city>-<country code>`, for example `eiffel-tower-paris-fr`. A Capture is matched to a Sight by Wikidata ID first, then by slug. If neither matches, a new Sight is created. GPS is optional: when it is available it is only used as an extra check (distance to the Sight), never as the key.

## Consequences

- Duplicate Sights, where two AIs produce different slugs for the same thing, are accepted. They only cost tokens, and they can be merged later.
- Collisions, where two different things get the same slug, would show the wrong Description. The city and country in the slug are there to prevent them.
- When a Capture with a Wikidata ID matches an existing Sight by slug, the ID is added to that Sight, so no duplicate is created.
- **Detailed** Descriptions are offered only for Sights with a Wikidata ID, because Wikipedia is the reliable source behind them.

## Considered Options

- **Match on raw names**: breaks across languages and spellings, and collides on common names such as "St. Mary's Church".
- **Match on name within a GPS radius**: GPS is often missing or inaccurate, especially indoors with Artworks.
