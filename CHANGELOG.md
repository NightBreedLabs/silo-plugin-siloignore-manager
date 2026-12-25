# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.1] - 2026-12-24

### Changed
- Bump version to `0.1.1` for the first Sigstore-signed release via Silo's shared `plugin-release.yml` workflow.

## [0.1.0] - 2026-12-24

### Added
- Initial Silo plugin implementation targeting `silo-plugin-sdk v0.44.0` (Go 1.26+).
- `scheduled_task.v1` capability (`sync_siloignore`, default daily at `04:15`).
- `event_consumer.v1` capability (`on_library_change`, subscribed to `catalog.library.changed` and `scan.completed`).
- Depth-aware `.siloignore` scanner supporting case-insensitive matching and optional lowercase/TitleCase variants.
- Managed block merging (`# BEGIN siloignore-manager` / `# END siloignore-manager`) to preserve user-defined rules.
- Atomic file writes, idempotency checks, symlink skipping, and safe `dry_run: true` default.
- Full `presentation` metadata and JSON Schema `global_config_schema` aligned with `silo-plugin-sdk`.
- Unit tests, `Makefile`, CI workflow, and Silo's shared Sigstore-signed `plugin-release.yml` release workflow targeting `Silo-Community/silo-plugins`.
- `.github/CODEOWNERS`, `CONTRIBUTING.md`, `LICENSE` (MIT), and [docs/DEPLOYMENT_AND_TESTING.md](docs/DEPLOYMENT_AND_TESTING.md) with anonymized production library metrics (4,134 title/series folders across 8 roots).
