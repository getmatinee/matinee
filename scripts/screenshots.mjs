// Copyright (C) 2024-2026 Swissmakers GmbH
// Author: Michael André Reber
// License: AGPL-3.0-or-later
// https://github.com/getmatinee/matinee

// Captures the web screenshots of the README from a running web and API service and downscales it to the size the repository carries

import { mkdir, readdir, rm, writeFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import path from 'node:path'

const require = createRequire(import.meta.url)
const { chromium } = require('playwright')
const sharp = require('sharp')

const web = process.env.MATINEE_SCREENSHOT_WEB_URL
const api = process.env.MATINEE_SCREENSHOT_API_URL
const username = process.env.MATINEE_SCREENSHOT_USER
const password = process.env.MATINEE_SCREENSHOT_PASSWORD
const outDir = process.env.MATINEE_SCREENSHOT_OUT || 'screenshots'
const only = (process.env.MATINEE_SCREENSHOT_ONLY || '').split(',').filter(Boolean)

if (!web || !api || !username || !password) {
  console.error('Set MATINEE_SCREENSHOT_WEB_URL, MATINEE_SCREENSHOT_API_URL, MATINEE_SCREENSHOT_USER and MATINEE_SCREENSHOT_PASSWORD')
  process.exit(1)
}

const viewport = { width: 1600, height: 1000 }
const rawDir = path.join(outDir, '.raw')

async function apiGet(token, route) {
  const response = await fetch(api + route, { headers: { Authorization: 'Bearer ' + token } })
  if (!response.ok) throw new Error(route + ' answered ' + response.status)
  return response.json()
}

// Detail pages only look finished with both images and an overview, so a title without them is never picked by itself
function pick(answer, wanted) {
  const list = Array.isArray(answer) ? answer : answer.media || []
  if (wanted) return list.find((m) => m.title === wanted)
  return list.find((m) => m.poster_url && m.backdrop_url && m.overview) || list[0]
}

async function resolveTargets(token) {
  const [films, series, albums] = await Promise.all(['/media?type=movie&limit=200', '/tv?limit=200', '/music?limit=200'].map((route) => apiGet(token, route)))
  const targets = {
    film: pick(films, process.env.MATINEE_SCREENSHOT_FILM),
    series: pick(series, process.env.MATINEE_SCREENSHOT_SERIES),
    album: pick(albums, process.env.MATINEE_SCREENSHOT_ALBUM),
  }
  for (const [kind, item] of Object.entries(targets)) if (!item) throw new Error('no ' + kind + ' with that title')
  return targets
}

// The theme provider trusts the ui_theme the account answers with, so the answer is rewritten in the browser and the server account stays untouched
async function open(browser, auth) {
  const context = await browser.newContext({ viewport, deviceScaleFactor: 1, locale: 'en-US' })
  await context.route('**/api/me/account', async (route) => {
    if (route.request().method() !== 'GET') return route.continue()
    const response = await route.fetch()
    const account = await response.json()
    await route.fulfill({ response, json: { ...account, ui_theme: 'dark' } })
  })
  await context.addInitScript((session) => {
    localStorage.setItem('token', session.token)
    localStorage.setItem('refresh_token', session.refresh_token)
    localStorage.setItem('user', JSON.stringify(session.user))
    localStorage.setItem('ui_theme', 'dark')
  }, auth)
  return context
}

// Lazy images that never decode would hold the frame forever, so the artwork wait is bounded and a slow tile misses the shot
async function settle(page, extra = 0) {
  await page.waitForLoadState('networkidle', { timeout: 15000 }).catch(() => {})
  await page.evaluate(async () => {
    const pending = Array.from(document.images).filter((i) => !i.complete)
    const loaded = Promise.all(pending.map((i) => new Promise((r) => { i.onload = r; i.onerror = r })))
    await Promise.race([loaded, new Promise((r) => setTimeout(r, 8000))])
    if (document.fonts) await Promise.race([document.fonts.ready, new Promise((r) => setTimeout(r, 3000))])
  }).catch(() => {})
  await page.waitForTimeout(1200 + extra)
}

function shots(t) {
  const list = [
    { name: 'home', path: '/', extra: 1500 },
    { name: 'film', path: '/movies/detail?id=' + t.film.id },
    { name: 'series', path: '/tv/detail?id=' + t.series.id, extra: 1500, prepare: showSeasons },
    { name: 'music', path: '/music/detail?id=' + t.album.id },
  ]
  return only.length ? list.filter((s) => only.includes(s.name)) : list
}

// The hero fills the first screen, so the frame scrolls until the season tabs and the first episodes show
async function showSeasons(page) {
  await page.getByText('Season 1', { exact: true }).first().evaluate((el) => window.scrollBy(0, el.getBoundingClientRect().top - 260))
  await page.waitForTimeout(2500)
}

// One unreachable page must not strand the whole run, so every frame carries its own deadline
function withDeadline(work, ms, label) {
  return Promise.race([work, new Promise((_, reject) => setTimeout(() => reject(new Error(label + ' exceeded ' + ms + 'ms')), ms))])
}

async function capture(browser, auth, shot) {
  const context = await open(browser, auth)
  const page = await context.newPage()
  const errors = []
  page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text().slice(0, 200)) })
  try {
    await page.goto(web + shot.path, { waitUntil: 'domcontentloaded', timeout: 60000 })
    await withDeadline(settle(page, shot.extra || 0), 60000, 'settle')
    if (shot.prepare) await withDeadline(shot.prepare(page), 60000, 'prepare')
    await page.screenshot({ path: path.join(rawDir, shot.name + '.png') })
    return { name: shot.name, ok: true, errors }
  } catch (error) {
    return { name: shot.name, ok: false, errors: errors.concat(error.message) }
  } finally {
    await context.close()
  }
}

// Repository weight matters more than pixel depth, so every frame lands as a bounded progressive JPEG
async function optimise() {
  const files = (await readdir(rawDir)).filter((f) => f.endsWith('.png'))
  const report = []
  for (const file of files) {
    const target = path.join(outDir, file.replace(/\.png$/, '.jpg'))
    const info = await sharp(path.join(rawDir, file))
      .resize({ width: 1600, withoutEnlargement: true })
      .jpeg({ quality: 78, progressive: true, mozjpeg: true })
      .toFile(target)
    report.push({ file: path.basename(target), bytes: info.size })
  }
  return report
}

const auth = await (await fetch(api + '/auth/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ username, password }),
})).json()
if (!auth.token) throw new Error('login did not return a token')

if (!only.length) await rm(rawDir, { recursive: true, force: true })
await mkdir(rawDir, { recursive: true })

const targets = await resolveTargets(auth.token)
console.log('titles ' + Object.values(targets).map((item) => item.title).join(', '))

const browser = await chromium.launch({ args: ['--no-sandbox'] })
const results = []
for (const shot of shots(targets)) {
  const result = await capture(browser, auth, shot)
  results.push(result)
  console.log((result.ok ? 'ok   ' : 'FAIL ') + result.name + (result.errors.length ? '  console ' + result.errors.length : ''))
  for (const line of result.errors.slice(0, 3)) console.log('       ' + line)
}
await browser.close()

const sizes = await optimise()
const total = sizes.reduce((sum, s) => sum + s.bytes, 0)
for (const s of sizes) console.log(s.file.padEnd(38) + (s.bytes / 1024).toFixed(0).padStart(6) + ' KiB')
console.log('total'.padEnd(38) + (total / 1024 / 1024).toFixed(2).padStart(6) + ' MiB')
await writeFile(path.join(rawDir, 'report.json'), JSON.stringify({ results, sizes }, null, 1))
