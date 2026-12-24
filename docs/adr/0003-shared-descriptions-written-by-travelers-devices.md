# Shared Descriptions are written by Travelers' devices

> **Renamed:** a *Description* is now called an **Insight** (see `GLOSSARY.md`). This ADR keeps the term used when it was written.

Every Identified Sight's Description is cached and shared with all Travelers. Because AI runs on the phone (ADR-0002), the first Traveler to capture a Sight generates its Description on their device and uploads it, and the backend cannot verify that it came from an AI. For the first run we accept this. Each Description records the Traveler and AI Provider that produced it, Travelers can report a Description, and an admin can delete it so it gets generated again. This goes away when self-hosted AI makes the server the only writer.

## Considered Options

- **The server generates shared Descriptions with the app's own key**: safe, but the app pays for AI, which goes against ADR-0001.
- **A Description is shared only after several Travelers agree on it, or an admin approves it**: more robust, but too complex for the first run.
