# Contributing

Thanks for helping improve **SiloIgnore Manager**!

## Development Setup

- Requires **Go 1.26+** (tested with Go 1.27.5).
- Run tests:
  ```sh
  go mod tidy
  make test
  ```
- Build cross-platform binaries and checksums:
  ```sh
  make build-all
  ```
- Verify the embedded manifest and checksum:
  ```sh
  ./dist/plugin-linux-amd64 manifest
  ```

## Guidelines

- Keep `manifest.json` aligned with the pinned `github.com/Silo-Server/silo-plugin-sdk` protobuf contracts.
- Always add or update unit tests in `sync_test.go` when changing pattern generation, depth handling, or managed-block merging.
- Never silently overwrite user lines outside the `# BEGIN siloignore-manager` / `# END siloignore-manager` markers.
- Keep `dry_run: true` as the safe default for fresh installs.
- Update `CHANGELOG.md` and `README.md` for user-visible changes.

## Releases

Tagging `vX.Y.Z` triggers `.github/workflows/release.yml`, which builds `plugin-linux-amd64`, `plugin-linux-arm64`, and `checksums.txt`, and publishes them on a GitHub Release.
