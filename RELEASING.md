# Releasing WayFoundry & WayFoundry-UI

WayFoundry and WayFoundry-UI ship on a **synchronized SemVer 2.0.0 release train** from a single GitHub Release page, while maintaining Go's required subpath module tags so both Go modules remain independently consumable via `go get` and `go install`.

---

## Versioning Policy

WayFoundry tracks two clean, decoupled SemVer 2.0.0 layers:

1. **Specification & Wire-Contract Version** (`SpecVersion` / `ContractVersion`):
   - Currently `0.1.0-alpha` (`WAYFOUNDRY-RUNTIME 0.1.0-alpha`).
   - Shared across generated manifests, event journals, run projections, JSON schemas, and `wayfoundry-ui`.
   - Remains stable across compatible alpha patch/pre-release iterations (`v0.1.0-alpha.1`, `v0.1.0-alpha.2`, …) so bugfix releases do not break existing manifests, L2/L3 databases, or `wayfoundry-ui` compatibility.
2. **Software Release Version** (Git tags, Go modules, downloadable binaries):
   - Follows strict SemVer 2.0.0:
     - Alpha pre-releases: `v0.1.0-alpha.1`, `v0.1.0-alpha.2`, …
     - Beta releases: `v0.1.0-beta.1`, …
     - Release candidates: `v0.1.0-rc.1`, …
     - Stable releases: `v0.1.0`, `v0.1.1`, `v0.2.0`, `v1.0.0`
   - Alpha and dry-run tags (`-alpha*`, `-dryrun*`) are published as **GitHub Pre-releases** (`make_latest: false`). Beta (`-beta*`), release-candidate (`-rc*`), and stable (`vX.Y.Z`) tags are published as **Latest** releases (`prerelease: false`, `make_latest: true`).

---

## What the Release Pipeline Does

Pushing a root SemVer tag `vX.Y.Z[-prerelease]` triggers [`.github/workflows/release.yml`](.github/workflows/release.yml):

1. **Validate & Quality Gates:** Verifies strict SemVer format, confirms the commit is an ancestor of `origin/main`, and runs `gofmt`, `go mod tidy -diff`, `go vet`, `go test -race`, `govulncheck`, zero-import isolation guard, and `wayfoundry-ui` viewer tests.
2. **Cross-Compile, Package & SBOMs:** Builds reproducible `CGO_ENABLED=0` binaries for 6 targets (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`) with injected `Version`, `Commit`, and `BuildDate` metadata; packages `.tar.gz` (Linux/macOS) and `.zip` (Windows) archives with `README.md` and `LICENSE`; generates SPDX JSON SBOMs and `checksums.txt`.
3. **Native-OS Smoke Tests (Pre-Publish Gate):** Downloads the packaged archives on `ubuntu-latest`, `macos-latest`, and `windows-latest`, verifies SHA-256 checksums, extracts binaries, checks `version` output, compiles/checks `hello-world`, verifies `wayfoundry new` pins the released module version, and launches `wayfoundry-ui serve --demo` to check `/api/v1/health` and `/api/v1/manifest`.
4. **Attest, Sync Go Tags & Publish:** Generates GitHub SLSA Build Provenance attestations (`actions/attest-build-provenance`), creates & pushes synchronized Go module tags `wayfoundry/vX.Y.Z...` and `wayfoundry-ui/vX.Y.Z...`, and publishes a single unified GitHub Release containing all archives, checksums, SBOMs, and categorized release notes.
5. **Deploy Website & Docs to Cloudflare Pages:** Invokes [`.github/workflows/deploy-site.yml`](.github/workflows/deploy-site.yml) to validate coverage/schemas, build the combined `site/` bundle (landing page + `/docs/`), deploy to the `wayfoundry` Cloudflare Pages project (`https://wayfoundry.dev`), and smoke-check the live URLs.

---

## One-Time GitHub Secrets Setup (Cloudflare Pages)

Add the following repository secrets under **Settings → Secrets and variables → Actions** so releases (and manual deploys) can publish to Cloudflare Pages:

- `CLOUDFLARE_API_TOKEN` — Cloudflare API token with **Account → Cloudflare Pages → Edit** permission.
- `CLOUDFLARE_ACCOUNT_ID` — Your Cloudflare Account ID.
- *(Optional repository variable)* `CLOUDFLARE_PAGES_PROJECT` — Defaults to `wayfoundry`.

To deploy docs or landing-page changes outside a binary release, run **Actions → Deploy Website & Docs → Run workflow**.

---

## Pre-Flight Dry Run (Recommended Before Every Release)

Before tagging `main`, trigger a dry-run build from the **Actions** tab → **Release WayFoundry & WayFoundry-UI** → **Run workflow**:

- Supply a dry-run SemVer input (e.g., `v0.1.0-alpha.1-dryrun`).
- This executes Steps 1–3 (full quality gates, 6-target build, SBOMs, checksums, and native Linux/macOS/Windows smoke tests) and uploads the `release-dist` artifact without creating tags or publishing a GitHub Release.

---

## Cutting a Release

1. Ensure `main` is green across all CI workflows (`WayFoundry CI`, `WayFoundry-UI CI`, `Cross-Module Contract Integration`, `Docs & Conformance CI`).
2. Pull the latest `main` and confirm a clean working tree:

   ```bash
   git checkout main
   git pull --ff-only origin main
   git status
   ```

3. Create and push an annotated SemVer tag (do **not** manually push `wayfoundry/v*` or `wayfoundry-ui/v*` — the release workflow syncs those automatically after all smoke tests pass):

   ```bash
   git tag -a v0.1.0-alpha.1 -m "Release WayFoundry & WayFoundry-UI v0.1.0-alpha.1"
   git push origin v0.1.0-alpha.1
   ```

4. Monitor the **Release WayFoundry & WayFoundry-UI** workflow run in GitHub Actions.
5. Once published, verify:
   - The GitHub Release page lists all 12 platform archives, 2 SPDX SBOMs, and `checksums.txt`, with **Latest** set for `-beta`/`-rc`/stable tags (and **Pre-release** only for `-alpha` tags).
   - `go install github.com/dustinnoe/wayfoundry/wayfoundry/cmd/wayfoundry@v0.1.0-alpha.1` and `go install github.com/dustinnoe/wayfoundry/wayfoundry-ui/cmd/wayfoundry-ui@v0.1.0-alpha.1` resolve cleanly.

---

## Future Signing & Package Managers

The `build` and `publish` jobs are structured so that before `v1.0.0` (or beta), the following can be added without redesigning the pipeline:

- macOS Developer ID code signing & notarization (`codesign` / `notarytool`)
- Windows Authenticode signing (Azure Trusted Signing / DigiCert)
- Homebrew tap & Scoop / Winget manifest auto-updates
