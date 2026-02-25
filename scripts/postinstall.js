#!/usr/bin/env bun

import { spawnSync } from 'child_process';
import https from 'https';
import fs from 'fs';
import path from 'path';
import { pipeline } from 'stream';
import { promisify } from 'util';
import { fileURLToPath } from 'url';

const streamPipeline = promisify(pipeline);

// Get __dirname equivalent in ES modules
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// Get package version from package.json
const packageJsonPath = path.join(__dirname, '..', 'package.json');
const packageJson = JSON.parse(fs.readFileSync(packageJsonPath, 'utf8'));
const VERSION = packageJson.version;

// Detect platform and architecture
const PLATFORM = process.platform; // 'darwin', 'linux'
const ARCH = process.arch; // 'x64', 'arm64'

// Map Node.js platform names to Go GOOS names
const PLATFORM_MAP = {
  'darwin': 'darwin',
  'linux': 'linux'
};

// Map Node.js arch names to Go GOARCH names
const ARCH_MAP = {
  'x64': 'amd64',
  'arm64': 'arm64'
};

const goPlatform = PLATFORM_MAP[PLATFORM];
const goArch = ARCH_MAP[ARCH];

if (!goPlatform || !goArch) {
  console.error(`Unsupported platform: ${PLATFORM}-${ARCH}`);
  console.error('branch-select only supports: linux-x64, linux-arm64, darwin-x64, darwin-arm64');
  process.exit(1);
}

// Construct download URL
const BINARY_NAME = `branch-select-${goPlatform}-${goArch}`;

const GITHUB_RELEASE_URL = `https://github.com/Bhacaz/branch-select/releases/download/v${VERSION}/${BINARY_NAME}`;

const BIN_DIR = path.join(__dirname, '..', 'bin');
const BINARY_PATH = path.join(BIN_DIR, 'branch-select');

async function downloadBinary() {
  console.log(`Downloading branch-select v${VERSION} for ${goPlatform}-${goArch}...`);
  console.log(`URL: ${GITHUB_RELEASE_URL}`);

  return new Promise((resolve, reject) => {
    const downloadFromUrl = (url) => {
      https.get(url, (response) => {
        // Handle redirects
        if (response.statusCode === 302 || response.statusCode === 301) {
          const redirectUrl = response.headers.location;
          console.log(`Following redirect to: ${redirectUrl}`);
          downloadFromUrl(redirectUrl);
          return;
        }

        if (response.statusCode !== 200) {
          reject(new Error(`Failed to download: HTTP ${response.statusCode}`));
          return;
        }

        const writeStream = fs.createWriteStream(BINARY_PATH);
        streamPipeline(response, writeStream)
          .then(resolve)
          .catch(reject);
      }).on('error', reject);
    };

    downloadFromUrl(GITHUB_RELEASE_URL);
  });
}

async function install() {
  try {
    // Ensure bin directory exists
    if (!fs.existsSync(BIN_DIR)) {
      fs.mkdirSync(BIN_DIR, { recursive: true });
    }

    // Download the binary
    await downloadBinary();

    // Make it executable
    fs.chmodSync(BINARY_PATH, 0o755);

    console.log('✓ Installation complete!');
    console.log(`Binary installed to: ${BINARY_PATH}`);
    console.log('\nRun "branch-select" or "git bs" (after adding git alias) to use it!');
  } catch (error) {
    console.error('Installation failed:', error.message);
    console.error('\nYou can manually download the binary from:');
    console.error(`https://github.com/Bhacaz/branch-select/releases/tag/v${VERSION}`);
    process.exit(1);
  }
}

install();
