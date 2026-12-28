---
name: release
description: Release a new version of todomanager. Two publish channels - the container image (bump appVersion, push a `v<appVersion>` tag, image-release.yml builds+pushes to GHCR and creates a GitHub Release) and the Helm chart (bump chart `version`, merge to main, chart-release.yml publishes the chart as an OCI artifact to `oci://ghcr.io/jo-hoe/charts/todomanager`). CRITICAL: the chart templates default the image tag to .Chart.AppVersion, so any appVersion bump MUST also bump the chart `version` or the published chart strands users on the old image. Release types - app release (image + chart, the default when app code changes), chart-only (chart version only), and a discouraged opt-in image-only. Uses a PR-based flow so CI (lint + tests on ubuntu and windows) runs green before anything is tagged or published. Run in foreground so step progress is visible in real time.
allowedTools:
  - Read
  - Edit
  - Bash(git *)
  - Bash(gh *)
  - Bash(helm *)
  - Bash(grep *)
  - Bash(go *)
  - Bash(timeout *)
  - Bash(sleep *)
  - Bash(for *)
  - Bash(seq *)
---

## Release process for todomanager

Follow these steps in order. Do not skip steps. After each step, report completion with a one-line status.

> **Core principle - commit, push, and go green FIRST.** Any uncommitted or unpushed code/chart
> changes must land on `main` via a **pull request whose CI is green and which has been merged**
> BEFORE any tag is pushed. Never tag or publish from a dirty or unmerged working tree.

> **This repo has two SEPARATE release channels.**
>
> | Channel | Trigger | Bump | Result |
> |---------|---------|------|--------|
> | **Image** | push tag `v<appVersion>` | `appVersion` in Chart.yaml | `ghcr.io/jo-hoe/todomanager:<appVersion>` + GitHub Release |
> | **Chart** | commit on `main` changing `charts/todomanager/Chart.yaml` `version` | chart `version` | `oci://ghcr.io/jo-hoe/charts/todomanager:<version>` |
>
> **Critical ordering (image before chart):** push the `v<appVersion>` image tag and let the
> image build finish BEFORE the chart publishes, so the chart never references a missing image.

### Polling rules (apply to EVERY gh wait)

- **Never use jq `//` default operator** - under Git-Bash `//` is rewritten by MSYS path
  conversion. Query `status` and `conclusion` as separate `--json` fields and default in the
  shell with `${var:-pending}`.
- **Wrap every `gh` call in `timeout 25 gh ...`** so a hung call cannot stall the loop.
- **Hard iteration cap** - at most 12 iterations, 30s apart (~6 min ceiling). Always break at the
  cap; never loop unbounded.

Reusable status snippet:
```bash
S=$(timeout 25 gh run view "$RUN_ID" --repo jo-hoe/todomanager --json status -q .status 2>/dev/null)
C=$(timeout 25 gh run view "$RUN_ID" --repo jo-hoe/todomanager --json conclusion -q .conclusion 2>/dev/null)
echo "run: ${S:-?}/${C:-pending}"
```

### Step 1 - Determine version(s) and release type

Report: `[Step 1/7] Determining version and release type...`

```bash
grep -E '^version:|^appVersion:' charts/todomanager/Chart.yaml
git tag --sort=-v:refname | grep -E '^todomanager-' | head -3
git tag --sort=-v:refname | grep -E '^v[0-9]' | head -3
LAST_IMG=$(git tag --sort=-v:refname | grep -E '^v[0-9]' | head -1)
git log ${LAST_IMG}..HEAD --oneline
git diff ${LAST_IMG}..HEAD -- cmd/ internal/ go.mod go.sum Dockerfile charts/todomanager/
git status --short
```

**Pre-flight drift check:**
```bash
PUB_CHART_TAG=$(git tag --sort=-v:refname | grep -E '^todomanager-' | head -1)
PUB_APPVER=$(git show "${PUB_CHART_TAG}:charts/todomanager/Chart.yaml" 2>/dev/null \
  | grep -E '^appVersion:' | awk '{print $2}' | tr -d '"')
LATEST_IMG_TAG=$(git tag --sort=-v:refname | grep -E '^v[0-9]' | head -1 | sed 's/^v//')
echo "published chart ${PUB_CHART_TAG} declares appVersion=${PUB_APPVER}; latest image tag=v${LATEST_IMG_TAG}"
[ "$PUB_APPVER" != "$LATEST_IMG_TAG" ] \
  && echo "DRIFT: published chart points at a DIFFERENT image than the latest image tag." \
  || echo "OK: published chart appVersion matches latest image tag."
```

**Release types:**
- **App release (image + chart) - DEFAULT when app code changes** - bump BOTH `appVersion` and
  chart `version`. Push image tag FIRST (Step 4b), then merge chart bump (Step 4c).
- **Chart-only** - only chart files changed, `appVersion` not changing. Bump chart `version` only.
- **Image-only (discouraged, explicit opt-in only)** - bump `appVersion`, push tag, but do NOT
  bump chart `version`. Warn the user; only proceed with explicit confirmation.

Report: `[Step 1/7] Release type: <app|chart-only|image-only>, chart version: <v>, appVersion: <v>`

### Step 2 - Bump Chart.yaml

Report: `[Step 2/7] Bumping Chart.yaml...`

Edit `charts/todomanager/Chart.yaml`:
- **App release:** bump BOTH `appVersion: "<new>"` AND `version: <new>`.
- **Chart-only:** bump `version: <new>` only.
- **Image-only (opt-in):** bump `appVersion: "<new>"` only.

Run `make generate-helm-docs` and commit the updated `charts/todomanager/README.md` together
with the `Chart.yaml` bump.

Report: `[Step 2/7] Chart.yaml updated`

### Step 3 - Run tests and lint locally

Report: `[Step 3/7] Running tests and lint...`

```bash
go test ./... || { echo "[Step 3/7] tests failed"; exit 1; }
golangci-lint run ./... || { echo "[Step 3/7] lint failed"; exit 1; }
helm lint charts/todomanager || { echo "[Step 3/7] helm lint failed"; exit 1; }
```

Report: `[Step 3/7] Tests and lint green`

### Step 4 - Open a PR, wait for green CI

Report: `[Step 4/7] Opening release PR...`

**4.1 - Branch** (if on main):
```bash
git fetch origin
git switch -c release/<new-version> origin/main
```

**4.2 - Commit all release changes:**
```bash
git add charts/todomanager/Chart.yaml charts/todomanager/README.md <other changed files>
git commit -m "chore: release <summary> (chart <v> / appVersion <v>)"
```

**4.3 - Push and open PR:**
```bash
git push -u origin release/<new-version>
gh pr create --repo jo-hoe/todomanager --base main --fill \
  --title "release: <new-version>" \
  --body "Release. chart=<chart-v> appVersion=<app-v>"
PR=$(gh pr view --repo jo-hoe/todomanager --json number -q .number)
echo "PR=#$PR"
```

**4.4 - Wait for PR CI to go green** (required checks: lint, build (ubuntu-latest),
build (windows-latest)):
```bash
for i in $(seq 1 12); do
  CHECKS=$(timeout 25 gh pr view "$PR" --repo jo-hoe/todomanager \
    --json statusCheckRollup -q '[.statusCheckRollup[].conclusion] | join(",")' 2>/dev/null)
  echo "[Step 4/7] Poll $i/12 - checks: ${CHECKS:-pending}"
  if echo "$CHECKS" | grep -qiE 'failure|cancelled|timed_out'; then
    echo "[Step 4/7] PR checks failed: $CHECKS"; exit 1
  fi
  if echo "$CHECKS" | grep -qiE 'success' && ! echo "$CHECKS" | grep -qiE 'pending|,,|^$'; then
    echo "[Step 4/7] CI green"; break
  fi
  [ "$i" -eq 12 ] && { echo "[Step 4/7] ceiling reached without green CI"; exit 1; }
  sleep 30
done
```

- **Chart-only / image-only:** enable auto-merge (`gh pr merge "$PR" --auto --merge`) and skip to
  Step 4c once merged.
- **Full / no-release:** leave PR open and green; continue to Step 4b.

Report: `[Step 4/7] PR #<n> CI green`

### Step 4b - (FULL / IMAGE-ONLY) Publish the image via a v-tag

Report: `[Step 4b/7] Publishing image...`

> Skip for chart-only. For a full release, tag the PR branch tip (the CI-validated commit)
> before merging, so the chart publish in Step 4c happens after the image exists.

```bash
TAGREF=$(git rev-parse HEAD)   # on the release/<new-version> branch
git tag v<new-app-version> "$TAGREF"
git push origin v<new-app-version>
RUN_ID=$(timeout 25 gh run list --repo jo-hoe/todomanager --branch v<new-app-version> \
  --workflow "Release Image" --limit 1 --json databaseId -q '.[0].databaseId')
for i in $(seq 1 12); do
  S=$(timeout 25 gh run view "$RUN_ID" --repo jo-hoe/todomanager --json status -q .status 2>/dev/null)
  C=$(timeout 25 gh run view "$RUN_ID" --repo jo-hoe/todomanager --json conclusion -q .conclusion 2>/dev/null)
  echo "[Step 4b/7] Poll $i/12 - image build: ${S:-?}/${C:-pending}"
  [ "$S" = "completed" ] && [ "$C" = "success" ] && { echo "IMAGE_OK"; break; }
  if [ "$S" = "completed" ] && [ "$C" != "success" ]; then
    echo "image build failed: $C"; exit 1
  fi
  [ "$i" -eq 12 ] && { echo "ceiling reached"; exit 1; }
  sleep 30
done
```

Report: `[Step 4b/7] Image ghcr.io/jo-hoe/todomanager:<new-app-version> published`

### Step 4c - (FULL) Merge the PR to publish the chart

Report: `[Step 4c/7] Merging PR...`

```bash
gh pr merge "$PR" --repo jo-hoe/todomanager --merge
for i in $(seq 1 12); do
  STATE=$(timeout 25 gh pr view "$PR" --repo jo-hoe/todomanager --json state -q .state 2>/dev/null)
  echo "[Step 4c/7] Poll $i/12 - PR state: ${STATE:-?}"
  [ "$STATE" = "MERGED" ] && break
  [ "$i" -eq 12 ] && { echo "ceiling reached"; exit 1; }
  sleep 30
done
git switch main && git pull --ff-only origin main
```

Report: `[Step 4c/7] PR #<n> merged to main`

### Step 5 - (FULL / CHART-ONLY) Wait for chart-release workflow

Report: `[Step 5/7] Waiting for chart-release workflow...`

```bash
RUN_ID=$(timeout 25 gh run list --repo jo-hoe/todomanager --branch main \
  --workflow "Release Chart" --limit 1 --json databaseId -q '.[0].databaseId')
for i in $(seq 1 12); do
  S=$(timeout 25 gh run view "$RUN_ID" --repo jo-hoe/todomanager --json status -q .status 2>/dev/null)
  C=$(timeout 25 gh run view "$RUN_ID" --repo jo-hoe/todomanager --json conclusion -q .conclusion 2>/dev/null)
  echo "[Step 5/7] Poll $i/12 - chart release: ${S:-?}/${C:-pending}"
  [ "$S" = "completed" ] && [ "$C" = "success" ] && { echo "CHART_OK"; break; }
  if [ "$S" = "completed" ] && [ "$C" != "success" ]; then
    echo "chart release failed: $C"; exit 1
  fi
  [ "$i" -eq 12 ] && { echo "ceiling reached"; exit 1; }
  sleep 30
done
```

Report: `[Step 5/7] Chart-release workflow green`

### Step 6 - Verify published artifacts

Report: `[Step 6/7] Verifying published artifacts...`

**Chart** (full / chart-only) - published as OCI artifact to GHCR:
```bash
helm show chart oci://ghcr.io/jo-hoe/charts/todomanager --version <chart-version>
```

**Image** (app release / image-only):
```bash
IMG_RUN=$(timeout 25 gh run list --repo jo-hoe/todomanager --branch v<new-app-version> \
  --workflow "Release Image" --limit 1 --json databaseId -q '.[0].databaseId')
S=$(timeout 25 gh run view "$IMG_RUN" --repo jo-hoe/todomanager --json status -q .status 2>/dev/null)
C=$(timeout 25 gh run view "$IMG_RUN" --repo jo-hoe/todomanager --json conclusion -q .conclusion 2>/dev/null)
echo "image build: ${S:-?}/${C:-pending}"
[ "$S" = "completed" ] && [ "$C" = "success" ] \
  && echo "image published: ghcr.io/jo-hoe/todomanager:<new-app-version>" \
  || { echo "image build not successful - investigate"; exit 1; }
gh release view v<new-app-version> --repo jo-hoe/todomanager >/dev/null 2>&1 \
  && echo "GitHub Release v<new-app-version> present" \
  || echo "note: GitHub Release not found yet (may still be creating)"
```

**Post-release invariant** (app release only - the published chart must reference the new image):
```bash
PUB_APPVER=$(helm show chart oci://ghcr.io/jo-hoe/charts/todomanager \
  --version <chart-version> 2>/dev/null | grep -E '^appVersion:' | awk '{print $2}' | tr -d '"')
echo "published chart <chart-version> appVersion=${PUB_APPVER:-?}; released image=<new-app-version>"
if [ "$PUB_APPVER" != "<new-app-version>" ]; then
  echo "INVARIANT VIOLATED: published chart does not point at the released image."
  echo "Run a chart-only release bumping chart version with appVersion=<new-app-version>."
  exit 1
fi
echo "invariant holds: published chart appVersion matches released image"
```

Report: `[Step 6/7] Artifacts verified`

### Step 7 - Clean up the release branch

Report: `[Step 7/7] Cleaning up release branch...`

```bash
git branch -D release/<new-version> 2>/dev/null || true
git push origin --delete release/<new-version> 2>/dev/null || true
```

Report: `[Step 7/7] Branch release/<new-version> deleted`

### Final confirmation

Report what was released:
- PR: `#<n>` merged to main with green CI
- Chart: `oci://ghcr.io/jo-hoe/charts/todomanager:<chart-version>` (appVersion `<app-version>`), or `unchanged`
- Image: `ghcr.io/jo-hoe/todomanager:<new-app-version>` + GitHub Release `v<new-app-version>`, or `unchanged`
- Invariant: published chart `<chart-version>` appVersion == released image (or N/A for chart-only)
