# The schema baseline

task-ui carried a migration for every change, DML backfills included, and a filesystem migration that moved directory trees at boot. Both are gone.

Each owner keeps one `000_*.up.sql`: the instance's tables, the key store, the search index, the ask index. Every statement is `CREATE ... IF NOT EXISTS`, so a database that recorded the old migration names takes the baseline once without a second table. A statement that must alter a table is folded into its `CREATE`; a backfill that rewrote old values is deleted, because the values it rewrote no longer exist in the code.

A clean install creates the schema in one pass. `app.prepare` no longer moves folders: a workspace is made with `agent-data/` and `tree/`, and nothing else is renamed. `docs/restructure.md` records the layout the migration was building toward.
