# Migrations roll forward only; rollback means restoring a backup

Schema migrations are numbered `.sql` files embedded in the Go binary and applied by about 60 lines of our own code. There are no down migrations. Before applying any migration, `api migrate` copies the database with `VACUUM INTO backups/<timestamp>.db`. A bad release is rolled back by restoring that file and redeploying the previous binary. A bad migration is fixed with a new migration. We chose this because sqlite is a single file that can be backed up consistently, and because down migrations are rarely tested and often lose data.

## Considered Options

- **goose**: a lightweight library with up and down migrations. Rejected to avoid a dependency for down migrations we don't trust.
- **golang-migrate, Atlas**: heavier than this project needs.
