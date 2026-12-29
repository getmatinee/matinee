// Copyright (C) 2024-2026 Swissmakers GmbH
// Author: Michael André Reber
// License: AGPL-3.0-or-later
// https://github.com/getmatinee/matinee

// Exercises shared browser sessions of a temporary account against disposable running web and API services

import assert from 'node:assert/strict'
import { api, browserName, ignoreHTTPSErrors, launchBrowser, web, withTemporaryAccount } from './browser-fixture.mjs'

const json = { 'Content-Type': 'application/json' }
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

async function post(path, body) {
  const response = await fetch(api + path, { method: 'POST', headers: json, body: JSON.stringify(body) })
  const data = await response.json()
  assert.equal(response.status, 200, JSON.stringify(data))
  return data
}

function seedStorage(auth) {
  localStorage.setItem('token', auth.token)
  localStorage.setItem('refresh_token', auth.refresh_token)
  localStorage.setItem('user', JSON.stringify(auth.user))
}

async function storedSession(page) {
  return page.evaluate(() => ({
    token: localStorage.getItem('token'),
    refresh: localStorage.getItem('refresh_token'),
    user: JSON.parse(localStorage.getItem('user') || 'null'),
  }))
}

async function checkConcurrentRefresh(browser, account, delayedRejection) {
  const auth = await post('/auth/login', account)
  const context = await browser.newContext({ ignoreHTTPSErrors })
  try {
    const pages = await Promise.all([context.newPage(), context.newPage()])
    await context.addInitScript((auth) => {
      if (localStorage.getItem('refresh_token') || sessionStorage.getItem('seeded')) return
      sessionStorage.setItem('seeded', 'yes')
      localStorage.setItem('token', 'expired-token')
      localStorage.setItem('refresh_token', auth.refresh_token)
      localStorage.setItem('user', JSON.stringify({ ...auth.user, username: 'stale-profile-name', email: 'stale@example.test', is_admin: !auth.user.is_admin }))
    }, auth)
    const routes = []
    const replies = []
    await context.route('**/api/auth/refresh', async (route) => {
      routes.push(route)
      if (routes.length !== 2) return
      for (const request of routes) assert.equal(request.request().postDataJSON().refresh_token, auth.refresh_token)
      const responses = await Promise.all(routes.map((request) => request.fetch()))
      for (const response of responses) {
        assert.equal(response.status(), 200)
        replies.push(await response.json())
      }
      assert.equal(replies[0].refresh_token, replies[1].refresh_token)
      await routes[0].fulfill({ response: responses[0] })
      await pages[0].waitForFunction((expected) => localStorage.getItem('refresh_token') === expected, replies[0].refresh_token, { timeout: 10000 })
      if (delayedRejection) {
        await routes[1].fulfill({ status: 401, contentType: 'application/json', body: '{"error":"Invalid refresh token"}', headers: { 'Access-Control-Allow-Origin': web } })
      } else {
        await routes[1].fulfill({ response: responses[1] })
      }
    })
    await Promise.all(pages.map((page) => page.goto(web + '/')))
    const end = Date.now() + 30000
    while (Date.now() < end && (replies.length !== 2 || pages.some((page) => page.url().includes('/login')))) await sleep(200)
    assert.equal(routes.length, 2, 'both tabs must independently request refresh')
    assert.equal(replies.length, 2)
    await sleep(1500)
    for (const page of pages) {
      const stored = await storedSession(page)
      assert.equal(stored.refresh, replies[0].refresh_token, 'stored old=' + (stored.refresh === auth.refresh_token))
      assert.deepEqual(stored.user, auth.user, 'refresh must restore the current profile without dropping the session')
      assert.ok(!page.url().includes('/login'), page.url())
      const response = await fetch(api + '/me/account', { headers: { Authorization: 'Bearer ' + stored.token } })
      assert.equal(response.status, 200)
    }
    await Promise.all(pages.map((page) => page.evaluate(() => sessionStorage.setItem('seeded', 'yes'))))
    await pages[0].evaluate(() => {
      localStorage.removeItem('token')
      localStorage.removeItem('refresh_token')
      localStorage.removeItem('user')
    })
    await pages[1].waitForURL('**/login', { timeout: 10000 })
    console.log('PASS cross-tab logout updates the other tab')
    console.log('PASS real ' + browserName + ' tabs with shared localStorage, ' + (delayedRejection ? 'late losing 401 preserves winner' : 'simultaneous rotation returns same replacement'))
  } finally {
    await context.close()
  }
}

async function checkAccountOutage(browser, account) {
  const auth = await post('/auth/login', account)
  const context = await browser.newContext({ ignoreHTTPSErrors })
  try {
    await context.addInitScript(seedStorage, auth)
    await context.route('**/api/me/account', (route) => route.fulfill({ status: 503, contentType: 'application/json', body: '{"error":"temporary test outage"}', headers: { 'Access-Control-Allow-Origin': web } }))
    const page = await context.newPage()
    await page.goto(web + '/')
    await page.waitForTimeout(1500)
    assert.ok(!page.url().includes('/login'))
    assert.equal(await page.evaluate(() => localStorage.getItem('refresh_token')), auth.refresh_token)
    await context.unroute('**/api/me/account')
    await page.reload()
    await page.waitForTimeout(1000)
    assert.ok(!page.url().includes('/login'))
    console.log('PASS web initialization retains the session during a temporary account API failure')
  } finally {
    await context.close()
  }
}

async function main() {
  await withTemporaryAccount('tabs', async (account) => {
    const browser = await launchBrowser()
    try {
      for (const delayedRejection of [false, true]) await checkConcurrentRefresh(browser, account, delayedRejection)
      await checkAccountOutage(browser, account)
    } finally {
      await browser.close()
    }
  })
}

main().catch((error) => {
  console.error(error)
  process.exitCode = 1
})
