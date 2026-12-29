// Copyright (C) 2024-2026 Swissmakers GmbH
// Author: Michael André Reber
// License: AGPL-3.0-or-later
// https://github.com/getmatinee/matinee

// Browser engine, service URLs and the temporary account that the browser checks share against disposable services

import assert from 'node:assert/strict'
import { randomUUID } from 'node:crypto'
import { createRequire } from 'node:module'

const playwright = createRequire(import.meta.url)('playwright')

export const browserName = process.env.MATINEE_TEST_BROWSER || 'chromium'
assert.ok(['chromium', 'firefox', 'webkit'].includes(browserName), 'Unsupported MATINEE_TEST_BROWSER')
export const api = process.env.MATINEE_BROWSER_API_URL
export const web = process.env.MATINEE_BROWSER_WEB_URL
assert.ok(api && web, 'Set MATINEE_BROWSER_API_URL and MATINEE_BROWSER_WEB_URL to disposable review services')
export const ignoreHTTPSErrors = process.env.MATINEE_BROWSER_ALLOW_SELF_SIGNED === '1'

export function launchBrowser() {
  return playwright[browserName].launch({ headless: true, executablePath: process.env.MATINEE_BROWSER_EXECUTABLE || undefined })
}

// Hands run a fresh non-admin account and an API request helper, and deletes the account again however run ends
export async function withTemporaryAccount(prefix, run) {
  const administrator = { username: process.env.MATINEE_BROWSER_USERNAME, password: process.env.MATINEE_BROWSER_PASSWORD }
  assert.ok(administrator.username && administrator.password, 'Set MATINEE_BROWSER_USERNAME and MATINEE_BROWSER_PASSWORD to disposable admin credentials')
  const requests = await playwright.request.newContext({ ignoreHTTPSErrors })
  async function request(method, path, data, headers = {}, status = 200) {
    const response = await requests.fetch(api + path, { method, data, headers })
    const text = await response.text()
    assert.equal(response.status(), status, `${method} ${path}: ${text}`)
    return text ? JSON.parse(text) : null
  }
  let administratorAuth = {}
  let userID = ''
  try {
    const admin = await request('POST', '/auth/login', administrator)
    assert.equal(admin.user.is_admin, true, 'The fixture requires a disposable admin account')
    administratorAuth = { Authorization: 'Bearer ' + admin.token }
    const account = { username: `${prefix}-${browserName}-${randomUUID().slice(0, 8)}`, password: randomUUID() }
    const created = await request('POST', '/admin/users', { ...account, email: account.username + '@example.test', is_admin: false }, administratorAuth, 201)
    userID = created.id
    return await run(account, request)
  } finally {
    try {
      if (userID) await request('DELETE', '/admin/users/' + userID, undefined, administratorAuth)
    } finally {
      try {
        if (administratorAuth.Authorization) await request('POST', '/auth/logout', {}, administratorAuth)
      } finally {
        await requests.dispose()
      }
    }
  }
}
