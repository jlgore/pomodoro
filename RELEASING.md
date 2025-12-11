# Release Process

This project uses GoReleaser with GitHub Actions to automatically build and publish releases.

## Prerequisites

1. Push your code to GitHub
2. Make sure the repository name matches what's in the GoReleaser config
3. Ensure GitHub Actions are enabled in your repository settings

## Creating a Release

### 1. Commit and push your changes

```bash
git add .
git commit -m "Your commit message"
git push origin main
```

### 2. Create and push a version tag

```bash
# Create a new tag (follow semantic versioning)
git tag -a v0.1.0 -m "Release v0.1.0"

# Push the tag to GitHub
git push origin v0.1.0
```

### 3. Watch the automation

Once you push the tag, GitHub Actions will automatically:
- Build binaries for Linux, macOS, and Windows
- Create archives (.tar.gz for Unix, .zip for Windows)
- Generate checksums
- Create a GitHub release with all artifacts
- Generate a changelog from your commits

You can watch the progress at:
`https://github.com/jlgore/pomodoro/actions`

### 4. The release will be published

Once complete, your release will be available at:
`https://github.com/jlgore/pomodoro/releases`

## Version Numbering

Follow [Semantic Versioning](https://semver.org/):
- `v0.1.0` - Initial release
- `v0.1.1` - Bug fixes
- `v0.2.0` - New features (backwards compatible)
- `v1.0.0` - First stable release

## Testing Locally

You can test the GoReleaser config locally without creating a release:

```bash
# Install goreleaser
go install github.com/goreleaser/goreleaser@latest

# Test the build (creates snapshot, doesn't publish)
goreleaser release --snapshot --clean

# Built artifacts will be in ./dist/
```

## Troubleshooting

If the release fails:
1. Check the GitHub Actions logs
2. Verify your tag follows the format `v*` (e.g., v0.1.0)
3. Ensure you have write permissions to the repository
4. Check that the GITHUB_TOKEN has appropriate permissions

## First-Time Setup

Before your first release:
1. `.goreleaser.yml` - Update the repository owner if needed (already set to jlgore)
2. `README.md` - Already updated with your GitHub username (jlgore)
3. LICENSE file is already included (MIT License)
