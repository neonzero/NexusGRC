# Migrations

The prototype API still applies its schema at startup from `services/api/internal/platform/schema.go` so a fresh `docker compose up --build` is self-seeding. Versioned `.up.sql` / `.down.sql` files now mirror the Phase A hardening changes and provide the migration boundary for replacing startup schema application with `golang-migrate`.
