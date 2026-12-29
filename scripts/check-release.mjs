// Copyright (C) 2024-2026 Swissmakers GmbH
// Author: Michael André Reber
// License: AGPL-3.0-or-later
// https://github.com/getmatinee/matinee

// Check a complete release workspace without pushing, fetching or changing any checkout

import { execFileSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

process.chdir(fileURLToPath(new URL('..', import.meta.url)))
const local = process.argv[2] === '--local'
if (process.argv.length > (local ? 3 : 2)) throw new Error('Usage: node scripts/check-release.mjs [--local]')
const command = local ? 'check-local' : 'check-release'
const read = (file) => readFileSync(file, 'utf8')
const git = (dir, ...args) => execFileSync('git', ['-C', dir, ...args], { encoding: 'utf8' }).trim()
function check(ok, message) {
  if (!ok) {
    console.error(command + ': ' + message)
    process.exitCode = 1
  }
}

const version = read('matinee-server/internal/product/product.go').match(/^\s*Version\s*=\s*"([\d.]+)"/m)?.[1]
if (!version) throw new Error('Server version missing')
function checkPackage(dir, expected) {
  const { version } = JSON.parse(read(dir + '/package.json'))
  const lock = JSON.parse(read(dir + '/package-lock.json'))
  check(/^\d+\.\d+\.\d+$/.test(version), dir + ' needs a three-part version')
  if (expected) check(version === expected, dir + ' must match server ' + expected)
  check(lock.version === version && lock.packages?.['']?.version === version, dir + ' lockfile must match package.json')
  return version
}

checkPackage('matinee-web', version)
const clientsVersion = checkPackage('_dev/matinee-clients')

const recipes = new Set()
for (const dir of ['matinee-container', '_dev/matinee-rpm', '_dev/matinee-deb', '_dev/matinee-win']) {
  check(read(dir + '/VERSION').trim() === version, dir + '/VERSION must match server ' + version)
  if (dir === 'matinee-container') continue
  const hash = read(dir + '/fetch-source.sh').match(/FFMPEG_REF:-([a-f0-9]{40})/)?.[1]
  if (!hash) throw new Error(dir + ' lacks an FFmpeg commit')
  recipes.add(hash)
}
check(recipes.size === 1, 'Different FFmpeg pins in the native packages')

function run(file, args, env = process.env) {
  try {
    execFileSync(file, args, { env, stdio: 'inherit' })
  } catch {
    check(false, args[0] + ' did not pass')
  }
}

run(process.execPath, ['matinee-translations/scripts/check-locales.mjs'])
for (const script of ['matinee-web/scripts/sync-locales.mjs', '_dev/matinee-clients/scripts/sync-i18n.mjs', '_dev/matinee-tv/scripts/sync-i18n.mjs']) {
  run(process.execPath, [script, '--check'], { ...process.env, MATINEE_TRANSLATIONS: process.cwd() + '/matinee-translations', MATINEE_WEB: process.cwd() + '/matinee-web' })
}
run('python3', ['_dev/matinee-plugins/scripts/validate.py'])

if (!process.exitCode) {
  console.log(`${command}: server, web and packages ${version}, native apps ${clientsVersion}. Catalogs and plugin manifests verified.`)
}
if (local || process.exitCode) process.exit(process.exitCode ?? 0)

for (const hash of recipes) git('matinee-ffmpeg', 'cat-file', '-e', hash + '^{commit}')

const pins = new Set()
for (const file of [
  'matinee-server/.github/workflows/ci.yml',
  'matinee-web/.github/workflows/ci.yml',
  '_dev/matinee-clients/.github/workflows/build-android.yml',
  '_dev/matinee-clients/.gitea/workflows/build.yml',
  '_dev/matinee-tv/.github/workflows/build-tv-app.yml',
  '_dev/matinee-tv/.gitea/workflows/build.yml',
]) {
  if (file.includes('/.gitea/') && !existsSync(file)) continue
  const workflow = read(file)
  const pin = workflow.match(/repository:\s*[\w.-]+\/matinee-translations\s+ref:\s*([\w./-]+)/)?.[1]
  if (!pin) throw new Error(file + ' lacks a translation pin')
  pins.add(pin)
  if (!file.startsWith('matinee-web/')) {
    const web = workflow.match(/repository:\s*[\w.-]+\/matinee-web\s+ref:\s*([\w./-]+)/)?.[1]
    check(web === 'v' + version, file + ' must reference matinee-web v' + version)
  }
}
check(pins.size === 1, 'Different translation pins in CI: ' + [...pins].join(', '))
const translations = 'matinee-translations'
for (const pin of pins) {
  const commit = git(translations, 'rev-parse', '--verify', '--end-of-options', pin + '^{commit}')
  const changed = git(translations, 'diff', '--name-only', commit, '--', 'languages.json', 'locales')
  const extra = git(translations, 'ls-files', '--others', '--exclude-standard', '--', 'locales', 'languages.json')
  check(!changed && !extra, 'The release workflow selects ' + translations + ' ' + pin + ', which differs from the working files.' + '\n' + [changed, extra].filter(Boolean).join('\n'))
}
if (!process.exitCode) console.log('check-release: FFmpeg commit available locally, translation revision matches the catalogs')
