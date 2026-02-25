# Publishing Guide

This guide explains how to publish new releases of branch-select to both GitHub and NPM.

## Prerequisites

1. **GitHub Repository**: Ensure your code is pushed to GitHub
2. **NPM Account**: Create an account at [npmjs.com](https://www.npmjs.com/)
3. **NPM Token**: Generate an automation token:
   - Go to npmjs.com → Account → Access Tokens
   - Generate New Token → Choose "Automation" type
   - Copy the token

4. **Add NPM Token to GitHub**:
   - Go to your GitHub repo → Settings → Secrets and variables → Actions
   - Add new repository secret named `NPM_TOKEN`
   - Paste your NPM token as the value

5. **Local Tools** (managed by mise):
   - Go (for building binaries)
   - Bun (for NPM package management)
   - Install with: `mise install`

## Release Process

### 1. Update Version

Update the version in `package.json`:

```json
{
  "version": "1.0.0"  // Change this
}
```

### 2. Commit Changes

```bash
git add package.json
git commit -m "Bump version to 1.0.0"
git push
```

### 3. Create and Push Git Tag

```bash
# Create tag (must start with 'v')
git tag v1.0.0

# Push tag to GitHub
git push origin v1.0.0
```

### 4. Automated Release Process

Once you push the tag, GitHub Actions will automatically:

1. **Build binaries** for all platforms (linux/darwin, amd64/arm64)
2. **Create GitHub Release** with the binaries attached
3. **Publish to NPM** (after release is published)

### 5. Manual NPM Publish (if needed)

If automatic publishing fails, you can publish manually:

```bash
# Login to NPM (using bun)
bunx npm login

# Publish package
bunx npm publish --access public

# Or with npm directly
npm login
npm publish --access public
```

## Testing Locally

### Test NPM Installation Locally

```bash
# Ensure you have mise tools installed
mise install

# Create a test directory
mkdir test-install
cd test-install

# Pack the package with bun
cd /path/to/branch-select
bun pack

# Install from the tarball
cd ../test-install
bun install /path/to/branch-select/branch-select-1.0.0.tgz

# Test the binary
bunx branch-select
```

### Test Binary Downloads

Before releasing, ensure binaries are built:

```bash
# Build all platforms
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o branch-select-linux-amd64
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o branch-select-linux-arm64
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o branch-select-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o branch-select-darwin-arm64
```

## Version Numbering

Follow [Semantic Versioning](https://semver.org/):

- **MAJOR** (1.0.0): Breaking changes
- **MINOR** (0.1.0): New features, backwards compatible
- **PATCH** (0.0.1): Bug fixes, backwards compatible

## Checklist Before Release

- [ ] Update version in `package.json`
- [ ] Test the application locally
- [ ] Update README.md if needed
- [ ] Commit all changes
- [ ] Create and push git tag
- [ ] Wait for GitHub Actions to complete
- [ ] Verify GitHub Release is created
- [ ] Test NPM package installation: `bun install -g branch-select`
- [ ] Verify the binary works: `branch-select`

## Troubleshooting

### GitHub Release Not Created

- Check GitHub Actions logs in the "Actions" tab
- Ensure the tag starts with 'v' (e.g., v1.0.0)
- Verify the release.yml workflow is correct

### NPM Publish Failed

- Check that `NPM_TOKEN` secret is set correctly
- Verify NPM token has "Automation" access
- Check npm-publish.yml workflow logs
- Try manual publish: `bunx npm publish --access public`

### Binary Download Fails

- Ensure GitHub Release is published (not draft)
- Verify binary names match the pattern in postinstall.js
- Check that version in package.json matches the git tag

## First Time Setup

For the first release (v1.0.0):

1. Push code to GitHub
2. Set up NPM_TOKEN secret in GitHub
3. Create tag: `git tag v1.0.0 && git push origin v1.0.0`
4. Wait for automation to complete
5. Test: `bun install -g branch-select`
