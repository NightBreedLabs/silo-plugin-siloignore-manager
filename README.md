# SiloIgnore Manager

A [Silo](https://github.com/Silo-Server/silo-server) plugin built with [`silo-plugin-sdk`](https://github.com/Silo-Server/silo-plugin-sdk) (`v0.44.0`) that keeps `.siloignore` files updated for folders Silo does not support natively — such as `backdrops`, `Backdrops`, `extrathumbs`, `extrafanart`, `theme-videos`, and `trickplay`.

Because **only Silo reads `.siloignore`**, shared **Emby, Jellyfin, and Plex** libraries stay completely unaffected.

## Features

- **Scheduled task (`scheduled_task.v1`):** `sync_siloignore`, runs daily at `04:15` (server `TZ`) by default; override the schedule in the Silo Admin UI.
- **Event-driven (`event_consumer.v1`):** `on_library_change`, subscribed to `catalog.library.changed` and `scan.completed`.
- **Depth-aware rules:** Because `*` in `.siloignore` does not cross `/`, the plugin inspects each root up to `max_depth` and emits patterns only for depths where matching folders exist (e.g. `*/backdrops` for movies/shows and `*/*/backdrops` for season-level folders).
- **Non-destructive managed block:** Updates only the lines between `# BEGIN siloignore-manager (managed; edit outside this block)` and `# END siloignore-manager`, preserving any custom user rules outside that block.
- **Safe by default:** Starts with `dry_run: true`, skips symlinks, writes atomically, and leaves unchanged files untouched.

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

## Important Docker Note

Silo plugins run inside the `silo-server` container, and `RuntimeHost.ListLibraries` does not expose host filesystem paths to plugins. Therefore:

1. Provide the container paths explicitly in `library_roots`.
2. Ensure Silo has **write access** to those media mounts (a `:ro` bind mount cannot be written by the plugin). If you prefer keeping media `:ro` inside Silo, manage `.siloignore` from the host instead.

## Installation (Trusted Binary)

1. Download `plugin-linux-amd64` (or `plugin-linux-arm64`) and `checksums.txt` from [Releases](https://github.com/NightBreedLabs/silo-plugin-siloignore-manager/releases).
2. Verify the checksum:
   ```sh
   sha256sum -c checksums.txt --ignore-missing
   ```
3. Upload the binary in Silo Admin under **Plugins** and configure `settings`.
4. Run `Sync .siloignore files` once with `dry_run: true`, check the server logs, then set `dry_run: false`.

## Development

Requires **Go 1.26+** (tested with Go 1.27.5):

```sh
go mod tidy
make test
make build-all
./dist/plugin-linux-amd64 manifest
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CHANGELOG.md](CHANGELOG.md) for more details.

## Submitting to the Silo Community

- Report bugs or suggest features in [Issues](https://github.com/NightBreedLabs/silo-plugin-siloignore-manager/issues).
- Share releases in [Silo Discord](https://discord.gg/siloserver) or [Silo Discussions → Ideas](https://github.com/Silo-Server/silo-server/discussions/categories/ideas).
- For official catalog inclusion in [`Silo-Server/silo-plugins`](https://github.com/Silo-Server/silo-plugins), a plugin must be public, tagged `vX.Y.Z`, and bound in `catalog/official.go` (optionally signed with Silo's shared `plugin-release.yml` Sigstore workflow).

## License

[MIT](LICENSE) © 2026 NightBreedLabs
