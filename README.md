# SiloIgnore Manager

> **Status: Ready to install — pending submission to Silo-Community.**
> This plugin works today as a manual install and is being prepared for review and submission to the [Silo Approved Community Plugin Catalog](https://github.com/Silo-Community/silo-plugins). Until approved, Silo marks manual uploads as **Unverified**.

A [Silo](https://github.com/Silo-Server/silo-server) plugin built with [`silo-plugin-sdk`](https://github.com/Silo-Server/silo-plugin-sdk) (`v0.44.0`) that keeps `.siloignore` files updated for folders Silo does not support natively — such as `backdrops`, `Backdrops`, `extrathumbs`, `extrafanart`, `theme-videos`, and `trickplay`.

Because **only Silo reads `.siloignore`**, shared **Emby, Jellyfin, and Plex** libraries stay completely unaffected.

## Features

- **Scheduled task (`scheduled_task.v1`):** `sync_siloignore`, runs daily at `04:15` (server `TZ`) by default; override the schedule in the Silo Admin UI.
- **Event-driven (`event_consumer.v1`):** `on_library_change`, subscribed to `catalog.library.changed` and `scan.completed`.
- **Depth-aware rules:** Because `*` in `.siloignore` does not cross `/`, the plugin inspects each root up to `max_depth` and emits patterns only for depths where matching folders exist (e.g. `*/backdrops` for movies/shows and `*/*/backdrops` for season-level folders).
- **Non-destructive managed block:** Updates only the lines between `# BEGIN siloignore-manager (managed; edit outside this block)` and `# END siloignore-manager`, preserving any custom user rules outside that block.
- **Safe by default:** Starts with `dry_run: true`, skips symlinks, writes atomically, and leaves unchanged files untouched.
- **No external network access:** Operates solely on configured local library paths inside the Silo container.

## Install Right Now (Manual Upload)

Anyone can install this plugin today before community-catalog approval:

1. Download `plugin-linux-amd64` (or `plugin-linux-arm64`) and `checksums.txt` from [GitHub Releases](https://github.com/NightBreedLabs/silo-plugin-siloignore-manager/releases).
2. Verify the SHA-256 checksum:
   ```sh
   sha256sum -c checksums.txt --ignore-missing
   ```
3. In Silo, go to **Admin > Integrations > Plugins > Catalog → Install from a file** and upload the binary.
4. Open the plugin, fill in `settings` (see **Configuration** below), and keep `dry_run: true` for the first run.
5. Run **Sync .siloignore files** once, review the server logs, then set `dry_run: false`.

*Note: Silo does not auto-update manually uploaded plugins; upload a newer release binary to update.*

## Configuration

Configured under the plugin's **`settings`** entry in Silo's Admin UI (defined via `global_config_schema` JSON Schema in [manifest.json](manifest.json)):

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `library_roots` | string | `""` | Comma- or newline-separated absolute paths inside the Silo container. |
| `ignore_folder_names` | string | `backdrops,extrathumbs,extrafanart,theme-videos,trickplay` | Comma-separated folder names matched case-insensitively. |
| `max_depth` | integer (`1`-`6`) | `3` | Maximum directory depth below each root to scan. |
| `include_case_variants` | boolean | `true` | Emit both lowercase and TitleCase variants (e.g. `backdrops` and `Backdrops`) for case-sensitive filesystems. |
| `dry_run` | boolean | `true` | Log planned updates without writing `.siloignore` files. |

## Example Output

```text
# User custom rules stay untouched here

# BEGIN siloignore-manager (managed; edit outside this block)
*/*/Backdrops
*/*/Backdrops/*
*/*/backdrops
*/*/backdrops/*
*/Backdrops
*/Backdrops/*
*/backdrops
*/backdrops/*
*/Extrathumbs
*/Extrathumbs/*
*/extrathumbs
*/extrathumbs/*
# END siloignore-manager
```

## Real-World Deployment & Tested Library Size

Validated on a live **Ubuntu / Intel N150 / Docker omnibus Silo (`build-3844`)** installation sharing the same 5-disk media array with **Emby, Jellyfin, and Plex**:

- **4,134** top-level title/series folders across **8 library roots** (`2,809` movies, `315` TV series, `1,010` anime series)
- **3,389** `backdrops` / `Backdrops` folders (`3,341` depth-1 + `48` depth-2 inside `Season XX/`)
- **974** `extrathumbs` folders

Full details, deployment steps, and verification notes: [docs/DEPLOYMENT_AND_TESTING.md](docs/DEPLOYMENT_AND_TESTING.md).

## Important Docker Note

Silo plugins run inside the `silo-server` container, and `RuntimeHost.ListLibraries` does not expose host filesystem paths to plugins. Therefore:

1. Enter your container media root paths explicitly in `library_roots`.
2. Ensure Silo has **write access** to those media mounts (a `:ro` bind mount cannot be written by the plugin). If you prefer keeping media mounted `:ro`, manage `.siloignore` from the host instead.

## Development

Requires **Go 1.26+** (tested with Go 1.27.5):

```sh
go mod tidy
make test
make build-all
./dist/plugin-linux-amd64 manifest
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CHANGELOG.md](CHANGELOG.md) for more details.

## Approval Roadmap (`Silo-Community`)

- [x] Public repository with pinned `silo-plugin-sdk v0.44.0` (no local `replace` directives)
- [x] Passing unit tests (`go test -v ./...`) and static multi-arch builds
- [x] Complete `manifest.json` (`presentation`, `category`, JSON Schema `global_config_schema`)
- [x] `LICENSE` (MIT), `.github/CODEOWNERS`, `README.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, and [docs/DEPLOYMENT_AND_TESTING.md](docs/DEPLOYMENT_AND_TESTING.md)
- [x] Shared Silo signed release workflow (`Silo-Server/.github/.github/workflows/plugin-release.yml@main`)
- [ ] Maintainer review & transfer/inclusion in [`Silo-Community/silo-plugins`](https://github.com/Silo-Community/silo-plugins)

## License

[MIT](LICENSE) © 2026 NightBreedLabs
