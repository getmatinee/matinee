// Copyright (C) 2024-2026 Swissmakers GmbH
// Author: Michael André Reber
// License: AGPL-3.0-or-later
// https://github.com/getmatinee/matinee

// Source archives exclude runtime state, shared package files stay in sync, and copies that cannot be shared do not drift

import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { chmodSync, existsSync, mkdtempSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))

// The umbrella repository alone holds none of these, scripts/dev-setup.sh clones them beside it
const needsCheckouts = { skip: ['_dev/matinee-deb', '_dev/matinee-rpm', '_dev/matinee-win', 'matinee-container']
  .every((dir) => existsSync(path.join(root, dir))) ? false : 'needs the packaging and container checkouts from scripts/dev-setup.sh' }

const packageFile = (component, rel) => readFileSync(path.join(root, '_dev', component, rel), 'utf8')
const workspaceFile = (rel) => readFileSync(path.join(root, rel), 'utf8')

function between(text, first, last, label) {
  const start = text.indexOf(first)
  assert.notEqual(start, -1, `${label}: missing ${first}`)
  const end = text.indexOf(last, start)
  assert.notEqual(end, -1, `${label}: missing ${last}`)
  return text.slice(start, end + last.length)
}

// The Windows copy of fetch-source.sh differs only in its leading comment block
const afterHeader = (text) => text.replace(/^(#.*\n)+/, '')

test('shared Linux package units and configuration agree', needsCheckouts, () => {
  for (const [deb, rpm] of [
    ['debian/matinee-server.service', 'systemd/matinee-server.service'],
    ['debian/matinee-web.service', 'systemd/matinee-web.service'],
    ['debian/matinee.conf', 'config/matinee.conf'],
    ['fetch-source.sh', 'fetch-source.sh'],
  ]) {
    assert.equal(packageFile('matinee-deb', deb), packageFile('matinee-rpm', rpm), deb)
  }
  assert.equal(afterHeader(packageFile('matinee-deb', 'fetch-source.sh')),
    afterHeader(packageFile('matinee-win', 'fetch-source.sh')), 'matinee-win/fetch-source.sh')
})

test('every default for the FFmpeg image names one version, and each package README names the commit its fetch script pins', needsCheckouts, () => {
  const versions = new Map()
  for (const file of [
    'matinee-server/Containerfile',
    ...(existsSync(path.join(root, 'matinee-server/.gitea/workflows/build-image.yml')) ? ['matinee-server/.gitea/workflows/build-image.yml'] : []),
    'docker-compose.dev.yml',
    '.env.example',
    'matinee-container/docker-compose.build.yml',
    'matinee-container/.env.example',
    'docs/DOCKER.md',
    'docs/TRANSCODING.md',
    ...(existsSync(path.join(root, '_dev/scripts/server-recovery.py')) ? ['_dev/scripts/server-recovery.py'] : []),
  ]) {
    const found = [...workspaceFile(file).matchAll(/getmatinee\/matinee-ffmpeg:(\d+\.\d+\.\d+)/g)].map((match) => match[1])
    assert.notEqual(found.length, 0, `${file} names no FFmpeg image`)
    for (const version of found) versions.set(version, [...(versions.get(version) ?? []), file])
  }
  assert.equal(versions.size, 1, `FFmpeg image versions differ: ${JSON.stringify(Object.fromEntries(versions))}`)
  for (const component of ['matinee-deb', 'matinee-rpm', 'matinee-win']) {
    const [, ref] = packageFile(component, 'fetch-source.sh').match(/FFMPEG_REF="\$\{FFMPEG_REF:-([a-f0-9]{40})\}"/)
    assert.ok(packageFile(component, 'README.md').includes(ref), `${component}/README.md does not name ${ref}`)
  }
})

test('deployment stop budgets allow the server drain to complete', needsCheckouts, () => {
  for (const file of ['docker-compose.dev.yml', 'matinee-container/docker-compose.yml', 'matinee-container/docker-compose.prod.yml']) {
    const source = readFileSync(path.join(root, file), 'utf8')
    assert.match(source, /  backend:\n    stop_grace_period: 75s\n/, file)
  }
  assert.match(packageFile('matinee-deb', 'debian/matinee-server.service'), /^TimeoutStopSec=75s$/m)
  const quadlet = readFileSync(path.join(root, 'matinee-container/quadlet/matinee-backend.container'), 'utf8')
  assert.match(quadlet, /^StopTimeout=75$/m)
  assert.match(quadlet, /^TimeoutStopSec=90s$/m)
})

test('tagged packages fetch the selected FFmpeg commit instead of the branch tip', needsCheckouts, () => {
  const temp = mkdtempSync(path.join(tmpdir(), 'matinee-package-refs-'))
  try {
    const repositories = path.join(temp, 'repos')
    const sources = {
      'matinee-server': { 'LICENSE': 'test license', 'internal/product/product.go': 'const Version = "2.2.1"' },
      'matinee-web': { 'package.json': '{"version":"2.2.1"}', 'scripts/fetch-node.sh': 'node helper fixture' },
      'matinee-ffmpeg': { 'versions.env': 'FFMPEG_VERSION=9.0.1', 'common.sh': 'true', 'patches/series': '' },
    }
    let ffmpegRef
    for (const [repo, files] of Object.entries(sources)) {
      const directory = path.join(repositories, repo + '.git')
      mkdirSync(directory, { recursive: true })
      for (const [name, contents] of Object.entries(files)) {
        const file = path.join(directory, name)
        mkdirSync(path.dirname(file), { recursive: true })
        writeFileSync(file, contents)
      }
      const git = (...args) => execFileSync('git', args, { cwd: directory, encoding: 'utf8', stdio: 'pipe' }).trim()
      git('init', '--quiet', '--initial-branch=main')
      git('add', '.')
      git('-c', 'user.name=Package test', '-c', 'user.email=test@example.invalid', '-c', 'commit.gpgsign=false', 'commit', '--quiet', '-m', 'Release fixture')
      if (repo === 'matinee-ffmpeg') {
        ffmpegRef = git('rev-parse', 'HEAD')
        writeFileSync(path.join(directory, 'versions.env'), 'FFMPEG_VERSION=unreviewed')
        git('add', '.')
        git('-c', 'user.name=Package test', '-c', 'user.email=test@example.invalid', '-c', 'commit.gpgsign=false', 'commit', '--quiet', '-m', 'Branch tip fixture')
      } else {
        git('tag', 'v2.2.1')
        git('tag', 'v2.2.2')
      }
    }
    for (const component of ['matinee-deb', 'matinee-rpm', 'matinee-win']) {
      assert.match(packageFile(component, 'fetch-source.sh'), /FFMPEG_REF="\$\{FFMPEG_REF:-[a-f0-9]{40}\}"/)
      const output = path.join(temp, component)
      execFileSync('bash', [path.join(root, '_dev', component, 'fetch-source.sh'), '--tag', 'v2.2.1'], {
        env: { ...process.env, REPO_BASE: repositories, FFMPEG_REF: ffmpegRef, OUTDIR: output }, stdio: 'pipe',
      })
      const wrongTag = spawnSync('bash', [path.join(root, '_dev', component, 'fetch-source.sh'), '--tag', 'v2.2.2'], {
        env: { ...process.env, REPO_BASE: repositories, FFMPEG_REF: ffmpegRef, OUTDIR: output }, encoding: 'utf8',
      })
      assert.notEqual(wrongTag.status, 0)
      assert.match(wrongTag.stderr, /tag v2\.2\.2 does not match server version/)
      assert.equal(readFileSync(path.join(output, 'matinee-ffmpeg', 'versions.env'), 'utf8'), 'FFMPEG_VERSION=9.0.1')
      const archived = execFileSync('tar', ['xOzf', path.join(output, 'matinee-src.tar.gz'), 'matinee-2.2.1/matinee-ffmpeg/versions.env'], { encoding: 'utf8' })
      assert.equal(archived, 'FFMPEG_VERSION=9.0.1')
      assert.equal(readFileSync(path.join(output, 'fetch-node.sh'), 'utf8'), 'node helper fixture')
    }
  } finally {
    rmSync(temp, { recursive: true, force: true })
  }
})

test('package source archives exclude development state and credentials', needsCheckouts, () => {
  const temp = mkdtempSync(path.join(tmpdir(), 'matinee-package-test-'))
  try {
    const source = path.join(temp, 'source')
    const files = {
      'LICENSE': 'test license',
      'matinee-server/internal/product/product.go': 'const Version = "2.2.1"',
      'matinee-web/package.json': '{"version":"2.2.1"}',
      'matinee-ffmpeg/_dev/check.json': 'private report',
      'matinee-ffmpeg/tests/__pycache__/test.pyc': 'bytecode',
      'matinee-ffmpeg/source.tar.xz': 'download',
      'matinee-ffmpeg/ffmpeg/Makefile': 'extracted source',
      'matinee-server/.workspace/settings.json': 'test-settings',
      'matinee-web/PRIVATE.md': 'local notes',
      'matinee-web/.env.production': 'test-secret',
      'matinee-web/.matinee-mobile-build-123/tmp.js': 'build',
      'matinee-server/data.sqlite-wal': 'test-database',
      'matinee-web/scripts/fetch-node.sh': 'true',
      'matinee-web/.env.example': 'EXAMPLE=true',
      'matinee-web/.npm/cache.bin': 'test-cache',
      'matinee-web/README.md': 'public documentation',
      'matinee-web/public/asset name.svg': 'test asset',
      'matinee-ffmpeg/versions.env': 'FFMPEG_VERSION=8.1.2',
      'matinee-ffmpeg/common.sh': 'true',
      'matinee-ffmpeg/patches/series': '',
      'matinee-server/.env': 'test-secret',
      'matinee-server/matinee-dev.db': 'test-database',
      'matinee-server/matinee-dev.db-wal': 'test-wal',
      'matinee-server/dev-data/plugins/private.json': 'test-plugin-secret',
      'matinee-server/server': 'test-binary',
      'matinee-server/matinee-server': 'test-binary',
      'matinee-server/scan.log': 'test-log',
      'matinee-web/.env.local': 'test-secret',
      'matinee-web/.env.production.local': 'test-secret',
      'matinee-web/tsconfig.tsbuildinfo': 'test-build-state',
      'matinee-web/node_modules/example/index.js': 'test-dependency',
    }
    for (const [rel, content] of Object.entries(files)) {
      const dest = path.join(source, rel)
      mkdirSync(path.dirname(dest), { recursive: true })
      writeFileSync(dest, content)
    }
    for (const component of ['matinee-deb', 'matinee-rpm', 'matinee-win']) {
      const output = path.join(temp, component)
      execFileSync('bash', [path.join(root, '_dev', component, 'fetch-source.sh'), '--source', source], {
        env: { ...process.env, OUTDIR: output }, stdio: 'pipe',
      })
      const listing = execFileSync('tar', ['tzf', path.join(output, 'matinee-src.tar.gz')], { encoding: 'utf8' })
      const manifest = path.join(source, 'matinee-web/package.json')
      writeFileSync(manifest, '{"version":"2.2.0"}')
      const mixed = spawnSync('bash', [path.join(root, '_dev', component, 'fetch-source.sh'), '--source', source], {
        env: { ...process.env, OUTDIR: output }, encoding: 'utf8',
      })
      assert.notEqual(mixed.status, 0)
      assert.match(mixed.stderr, /web version 2\.2\.0 does not match server version/)
      writeFileSync(manifest, files['matinee-web/package.json'])
      assert.match(listing, /internal\/product\/product.go/)
      assert.match(listing, /\.env\.example/)
      assert.match(listing, /\/README\.md/)
      assert.match(listing, /public\/asset name\.svg/)
      assert.doesNotMatch(listing, /\/\.npm\/|\/_dev\/|__pycache__|source\.tar\.xz|matinee-ffmpeg\/ffmpeg\//)
      assert.doesNotMatch(listing, /PRIVATE\.md|\.workspace|\.matinee-mobile-build-|\.sqlite|\.env\.production\n|\/\.env\n|\.env\.local|\.env\.production\.local|matinee-dev\.db|dev-data|node_modules|matinee-server\/server\n|matinee-server\/matinee-server\n|\.log\n|\.tsbuildinfo\n/, component)
    }
  } finally {
    rmSync(temp, { recursive: true, force: true })
  }
})

test('the image and every package lay out the web server through the one matinee-web script', needsCheckouts, () => {
  const callers = {
    'matinee-web/Containerfile': workspaceFile('matinee-web/Containerfile'),
    'matinee-rpm/matinee.spec': packageFile('matinee-rpm', 'matinee.spec'),
    'matinee-deb/debian/rules': packageFile('matinee-deb', 'debian/rules'),
    'matinee-win/build.sh': packageFile('matinee-win', 'build.sh'),
  }
  for (const [file, text] of Object.entries(callers)) {
    assert.match(text, /sh (matinee-web\/)?scripts\/install-standalone\.sh /, file)
    assert.doesNotMatch(text, /\.next\/(standalone|static)/, file)
  }
})

test('the web layout carries the standalone server, its static assets and the public files', needsCheckouts, () => {
  const temp = mkdtempSync(path.join(tmpdir(), 'matinee-web-layout-'))
  try {
    for (const withPublic of [true, false]) {
      const web = path.join(temp, withPublic ? 'web' : 'web-without-public')
      const files = {
        'scripts/install-standalone.sh': workspaceFile('matinee-web/scripts/install-standalone.sh'),
        '.next/standalone/server.js': 'server',
        '.next/standalone/.next/server/app.js': 'compiled route',
        '.next/standalone/node_modules/next/index.js': 'traced dependency',
        '.next/static/chunks/main.js': 'chunk',
      }
      if (withPublic) files['public/logo.svg'] = 'logo'
      for (const [rel, content] of Object.entries(files)) {
        mkdirSync(path.dirname(path.join(web, rel)), { recursive: true })
        writeFileSync(path.join(web, rel), content)
      }
      const dest = path.join(temp, 'out', path.basename(web))
      execFileSync('sh', [path.join(web, 'scripts/install-standalone.sh'), dest], { stdio: 'pipe' })
      assert.equal(readFileSync(path.join(dest, 'server.js'), 'utf8'), 'server')
      assert.equal(readFileSync(path.join(dest, '.next/server/app.js'), 'utf8'), 'compiled route')
      assert.equal(readFileSync(path.join(dest, 'node_modules/next/index.js'), 'utf8'), 'traced dependency')
      assert.equal(readFileSync(path.join(dest, '.next/static/chunks/main.js'), 'utf8'), 'chunk')
      assert.deepEqual(readdirSync(path.join(dest, 'public')), withPublic ? ['logo.svg'] : [])
    }
  } finally {
    rmSync(temp, { recursive: true, force: true })
  }
})

test('a Node archive is kept only when it matches the release checksums', needsCheckouts, () => {
  const temp = mkdtempSync(path.join(tmpdir(), 'matinee-fetch-node-'))
  try {
    const mirror = path.join(temp, 'mirror')
    const bin = path.join(temp, 'bin')
    mkdirSync(path.join(mirror, 'v24.21.0'), { recursive: true })
    mkdirSync(bin)
    const archive = 'node-v24.21.0-linux-x64.tar.xz'
    writeFileSync(path.join(mirror, 'v24.21.0', archive), 'release archive')
    const digest = createHash('sha256').update('release archive').digest('hex')
    writeFileSync(path.join(bin, 'curl'), [
      '#!/bin/sh',
      'out=""',
      'while [ $# -gt 0 ]; do case "$1" in -o) out="$2"; shift 2 ;; -*) shift ;; *) url="$1"; shift ;; esac; done',
      'echo "$url" >> "$MIRROR/requests"',
      'file="$MIRROR/${url#https://nodejs.org/dist/}"',
      '[ -f "$file" ] || exit 22',
      'if [ -n "$out" ]; then cp "$file" "$out"; else cat "$file"; fi',
    ].join('\n') + '\n')
    chmodSync(path.join(bin, 'curl'), 0o755)
    const fetchNode = (sums, dir) => {
      writeFileSync(path.join(mirror, 'v24.21.0', 'SHASUMS256.txt'), sums)
      rmSync(path.join(mirror, 'requests'), { force: true })
      return spawnSync('sh', [path.join(root, 'matinee-web/scripts/fetch-node.sh'), '24.21.0', archive, dir], {
        env: { ...process.env, PATH: bin + path.delimiter + process.env.PATH, MIRROR: mirror }, encoding: 'utf8',
      })
    }

    const tampered = path.join(temp, 'tampered')
    let run = fetchNode(`${'0'.repeat(64)}  ${archive}\n`, tampered)
    assert.notEqual(run.status, 0)
    assert.equal(existsSync(path.join(tampered, archive)), false)

    const unlisted = path.join(temp, 'unlisted')
    run = fetchNode(`${digest}  node-v24.21.0-win-x64.zip\n`, unlisted)
    assert.notEqual(run.status, 0)
    assert.match(run.stderr, /not listed/)
    assert.equal(existsSync(path.join(unlisted, archive)), false)

    const good = path.join(temp, 'good')
    run = fetchNode(`${'f'.repeat(64)}  node-v24.21.0-win-x64.zip\n${digest}  ${archive}\n`, good)
    assert.equal(run.status, 0, run.stderr)
    assert.equal(readFileSync(path.join(good, archive), 'utf8'), 'release archive')
    assert.deepEqual(readdirSync(good), [archive])

    run = fetchNode('', good)
    assert.equal(run.status, 0, run.stderr)
    assert.equal(existsSync(path.join(mirror, 'requests')), false, 'a cached archive must not be downloaded again')
  } finally {
    rmSync(temp, { recursive: true, force: true })
  }
})

test('every build and CI file pins the same Node.js release', needsCheckouts, () => {
  const pins = {
    'matinee-web/Containerfile': /^FROM node:([0-9.]+)-alpine/m,
    '_dev/matinee-rpm/build.sh': /^NODE_VERSION="\$\{NODE_VERSION:-([0-9.]+)\}"$/m,
    '_dev/matinee-deb/build.sh': /^NODE_VERSION="\$\{NODE_VERSION:-([0-9.]+)\}"$/m,
    '_dev/matinee-win/build.sh': /^NODE_VERSION="\$\{NODE_VERSION:-([0-9.]+)\}"$/m,
    '_dev/matinee-clients/scripts/build-apk-container.sh': /^ {4}NODE_VERSION="([0-9.]+)"$/m,
    '_dev/matinee-clients/.gitea/workflows/build.yml': /node-version: ([0-9.]+)$/m,
    '_dev/matinee-clients/.github/workflows/build-android.yml': /node-version: ([0-9.]+)$/m,
    '_dev/matinee-tv/scripts/build-apk-container.sh': /^ {4}NODE_VERSION="([0-9.]+)"$/m,
    '_dev/matinee-mobile/scripts/build-apk-container.sh': /^ {4}NODE_VERSION="([0-9.]+)"$/m,
    '.gitea/workflows/test.yml': /node-version: ([0-9.]+)$/m,
    'matinee-web/.github/workflows/ci.yml': /node-version: ([0-9.]+)$/m,
    'matinee-server/.github/workflows/ci.yml': /node-version: ([0-9.]+)$/m,
    '_dev/matinee-tv/.gitea/workflows/build.yml': /node-version: ([0-9.]+)$/m,
    '_dev/matinee-tv/.github/workflows/build-tv-app.yml': /node-version: ([0-9.]+)$/m,
    '_dev/matinee-mobile/.gitea/workflows/build.yml': /node-version: ([0-9.]+)$/m,
    '_dev/matinee-mobile/.gitea/workflows/ios.yml': /node-version: ([0-9.]+)$/m,
    '_dev/matinee-mobile/.github/workflows/build.yml': /node-version: ([0-9.]+)$/m,
  }
  const versions = new Set()
  for (const [file, pattern] of Object.entries(pins)) {
    // The .gitea workflows exist only in the internal workspace, the public repositories leave them out
    if (file.includes('.gitea/') && !existsSync(path.join(root, file))) continue
    const match = workspaceFile(file).match(pattern)
    assert.ok(match, file)
    versions.add(match[1])
  }
  assert.equal(versions.size, 1, [...versions].join(', '))
})

test('the Android builds verify their Node archive like the shared fetch-node helper', needsCheckouts, () => {
  for (const repo of ['matinee-tv', 'matinee-clients']) {
    const tv = packageFile(repo, 'scripts/build-apk-container.sh')
    assert.match(tv, /curl -fsSL "https:\/\/nodejs\.org\/dist\/v\$NODE_VERSION\/SHASUMS256\.txt"/)
    assert.match(tv, /awk -v archive="\$ARCHIVE" "\\\$2 == archive" \/tmp\/node-shasums \| sha256sum -c -/)
  }
  for (const component of ['matinee-rpm', 'matinee-deb', 'matinee-win']) {
    assert.match(packageFile(component, 'build.sh'), /sh SOURCES\/fetch-node\.sh "\$NODE_VERSION" /, component)
    assert.doesNotMatch(packageFile(component, 'build.sh'), /nodejs\.org/, component)
  }
  assert.match(workspaceFile('_dev/matinee-mobile/scripts/build-apk-container.sh'), /sh \/repo\/matinee-web\/scripts\/fetch-node\.sh /)
  assert.doesNotMatch(packageFile('matinee-win', 'containers/Containerfile'), /nodejs\.org/)
})

test('the unified and archived Android builds keep their resource caps and failure handling', needsCheckouts, () => {
  const tv = workspaceFile('_dev/matinee-tv/scripts/build-apk-container.sh')
  const clients = packageFile('matinee-clients', 'scripts/build-apk-container.sh')
  const phone = workspaceFile('_dev/matinee-mobile/scripts/build-apk-container.sh')
  assert.match(clients, /:\/keystore\/upload\.keystore:ro,Z"/)
  assert.match(clients, /-e MATINEE_UPLOAD_KEYSTORE_PASSWORD\n/)
  assert.match(clients, /if \[ "\$rc" != "0" \]; then\n  podman rm -f "\$APP-build"[^]*?exit "\$rc"\nfi/)
  const blocks = [
    ['IMAGE="${BUILD_IMAGE:-', '\n'],
    ['BUILD_MEMORY_MB="${BUILD_MEMORY_MB:-', 'BUILD_MIN_FREE_MB="${BUILD_MIN_FREE_MB:-$BUILD_MEMORY_MB}"'],
    ['if [ "${BUILD_SKIP_PREFLIGHT:-0}" != "1" ]; then', 'run_prefix+=(ionice -c 3)'],
    ['    -v "$(cd "$(dirname "$MATINEE_UPLOAD_KEYSTORE")" && pwd):/keystore:ro,Z"', '    -e "MATINEE_UPLOAD_KEY_PASSWORD=${MATINEE_UPLOAD_KEY_PASSWORD:-}"'],
    ['  --init \\', '  --pids-limit "$BUILD_PIDS_LIMIT" \\'],
    ['if [ "$rc" != "0" ]; then', '  exit "$rc"\nfi'],
  ]
  const normalize = (text) => text.replace(/matinee-(tv|mobile|clients)-build/g, 'BUILD').replace(/^BUILD_NODE_MAX_OLD_SPACE_MB=.*\n/m, '')
  for (const [first, last] of blocks) {
    if (!first.includes('MATINEE_UPLOAD_KEYSTORE') && !first.includes('$rc')) {
      assert.equal(normalize(between(clients, first, last, 'clients')), normalize(between(tv, first, last, 'TV')), first)
    }
    assert.equal(normalize(between(tv, first, last, 'TV')), normalize(between(phone, first, last, 'phone')), first)
  }
})

test('the package builds derive the FFmpeg cache key the same way from the recipe they run', needsCheckouts, () => {
  const keys = new Set()
  for (const [component, recipe] of [['matinee-rpm', 'build-el.sh'], ['matinee-deb', 'build-debian.sh'], ['matinee-win', 'build-windows.sh']]) {
    const build = packageFile(component, 'build.sh')
    const key = build.match(/^ffkey=.*$/m)
    assert.ok(key, component)
    assert.ok(key[0].includes(`SOURCES/matinee-ffmpeg/${recipe} `), component)
    assert.match(build, new RegExp(`/work/SOURCES/matinee-ffmpeg/${recipe.replace('.', '\\.')}\\n`), component)
    keys.add(key[0].replace(recipe, 'RECIPE'))
    assert.equal(between(build, 'if [ -n "$SOURCE" ]; then', '\nfi', component),
      between(packageFile('matinee-rpm', 'build.sh'), 'if [ -n "$SOURCE" ]; then', '\nfi', 'matinee-rpm'), component)
  }
  assert.equal(keys.size, 1, [...keys].join('\n'))
})
