# Releasing omnictl

Version numbers follow [Semantic Versioning](https://semver.org/):

- `v0.x.y` while the CLI is still young and flags or targets may move.
- Bump patch for fixes, minor for new commands or drivers, major only when the CLI contract breaks.
- Tags use the `v` prefix, for example `v0.1.0`.

## How a release works

Pushing a tag like `v0.1.0` triggers `.github/workflows/release.yml`. That workflow:

1. runs `gofmt`, `go vet`, and `go test`;
2. builds static binaries for macOS, Linux, and Windows on amd64 and arm64;
3. packs `.tar.gz` archives for Unix and `.zip` for Windows;
4. writes `checksums.txt`;
5. creates a GitHub Release with generated notes and uploads all files.

## Cut a release

1. Update `CHANGELOG.md`: move items from `Unreleased` into the new version section and add the date.
2. Commit the changelog update.
3. Tag and push:

   ```bash
   git tag -a v0.1.0 -m "v0.1.0"
   git push origin v0.1.0
   ```

4. Check the Actions run and the release page:

   ```bash
   gh run list --workflow release.yml
   gh release view v0.1.0
   ```

## Build a local release check

```bash
make build VERSION=v0.1.0
./omnictl version
```

You should see `omnictl v0.1.0`.

## Install paths for users

- Download an archive from the GitHub Releases page.
- Or use Go directly:

  ```bash
  go install github.com/anamdesk/omnictl/cmd/omnictl@v0.1.0
  ```

  `go install` reads the module version, so `omnictl version` reports the tagged version even without Makefile flags.

Homebrew and similar package managers are not set up yet. Add them later only when there is real demand; release archives and `go install` cover most users for now.
