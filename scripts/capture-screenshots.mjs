#!/usr/bin/env node
/**
 * Zero-dependency automated screenshot generator for TeamBoard.
 *
 * Spins up an isolated temporary TeamBoard instance seeded via `seed-demo`,
 * drives headless Chromium/Chrome/Edge over native Node 22+ CDP WebSocket,
 * and captures crisp 2x screenshots into `docs/screenshots/`.
 *
 * Usage:
 *   node scripts/capture-screenshots.mjs [--binary path] [--out docs/screenshots] [--locale en-US|zh-CN] [--theme dark|light]
 */

import { spawn, spawnSync } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import net from 'node:net'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(__dirname, '..')

function parseArgs(argv) {
  const args = {
    binary: '',
    out: path.join(repoRoot, 'docs', 'screenshots'),
    locale: process.env.SCREENSHOT_LOCALE || 'en-US',
    theme: process.env.SCREENSHOT_THEME || 'dark',
    chrome: process.env.CHROME_PATH || '',
    width: 1440,
    height: 900,
  }
  for (let i = 0; i < argv.length; i++) {
    const k = argv[i]
    const v = argv[i + 1]
    if (k === '--binary' && v) { args.binary = path.resolve(v); i++ }
    else if (k === '--out' && v) { args.out = path.resolve(v); i++ }
    else if (k === '--locale' && v) { args.locale = v; i++ }
    else if (k === '--theme' && v) { args.theme = v; i++ }
    else if (k === '--chrome' && v) { args.chrome = v; i++ }
    else if (k === '--width' && v) { args.width = Number(v) || 1440; i++ }
    else if (k === '--height' && v) { args.height = Number(v) || 900; i++ }
  }
  if (!args.binary) {
    const ext = process.platform === 'win32' ? '.exe' : ''
    args.binary = path.join(repoRoot, 'backend', 'bin', `teamboard${ext}`)
  }
  return args
}

function findChrome(override) {
  if (override && existsSync(override)) return override
  const candidates = process.platform === 'win32'
    ? [
        'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
        'C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe',
        'C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe',
        'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',
      ]
    : process.platform === 'darwin'
      ? [
          '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
          '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
          '/Applications/Chromium.app/Contents/MacOS/Chromium',
        ]
      : [
          '/usr/bin/google-chrome',
          '/usr/bin/google-chrome-stable',
          '/usr/bin/chromium',
          '/usr/bin/chromium-browser',
          '/snap/bin/chromium',
        ]
  for (const p of candidates) {
    if (existsSync(p)) return p
  }
  throw new Error('No Chromium/Chrome/Edge executable found. Pass --chrome <path> or set CHROME_PATH.')
}

function getFreePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer()
    srv.unref()
    srv.on('error', reject)
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address()
      srv.close(() => resolve(port))
    })
  })
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function waitForHttp(url, timeoutMs = 20000) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    try {
      const res = await fetch(url)
      if (res.ok) return res
    } catch {
      // retry
    }
    await sleep(200)
  }
  throw new Error(`Timed out waiting for ${url}`)
}

class CDPClient {
  constructor(wsUrl) {
    this.ws = new WebSocket(wsUrl)
    this.nextId = 1
    this.pending = new Map()
    this.ready = new Promise((resolve, reject) => {
      this.ws.addEventListener('open', resolve)
      this.ws.addEventListener('error', (e) => reject(new Error(`CDP WebSocket error: ${e.message || e.type}`)))
    })
    this.ws.addEventListener('message', (ev) => {
      const msg = JSON.parse(String(ev.data))
      if (msg.id && this.pending.has(msg.id)) {
        const { resolve, reject } = this.pending.get(msg.id)
        this.pending.delete(msg.id)
        if (msg.error) reject(new Error(`CDP ${msg.error.code}: ${msg.error.message}`))
        else resolve(msg.result)
      }
    })
  }

  async send(method, params = {}) {
    await this.ready
    const id = this.nextId++
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject })
      this.ws.send(JSON.stringify({ id, method, params }))
    })
  }

  async eval(expression) {
    const res = await this.send('Runtime.evaluate', {
      expression,
      awaitPromise: true,
      returnByValue: true,
    })
    if (res?.exceptionDetails) {
      throw new Error(`Page eval error: ${res.exceptionDetails.text || JSON.stringify(res.exceptionDetails)}`)
    }
    return res?.result?.value
  }

  close() {
    try { this.ws.close() } catch { /* ignore */ }
  }
}

async function waitForPageReady(cdp, selector = 'main', timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    const ok = await cdp.eval(`(() => {
      if (document.readyState !== 'complete') return false;
      const el = document.querySelector(${JSON.stringify(selector)});
      if (!el) return false;
      const text = (el.innerText || '').trim();
      return text.length > 20 && !text.includes('加载中') && !text.includes('Loading...');
    })()`)
    if (ok) {
      await sleep(700)
      return
    }
    await sleep(250)
  }
  await sleep(600)
}

async function captureRoute(cdp, baseUrl, routePath, outPath, width, height) {
  await cdp.send('Page.navigate', { url: `${baseUrl}${routePath}` })
  await waitForPageReady(cdp, 'main')
  await cdp.send('Emulation.setDeviceMetricsOverride', {
    width,
    height,
    deviceScaleFactor: 2,
    mobile: false,
  })
  await sleep(300)
  const { data } = await cdp.send('Page.captureScreenshot', {
    format: 'png',
    fromSurface: true,
  })
  const buf = Buffer.from(data, 'base64')
  writeFileSync(outPath, buf)
  console.log(`[screenshot] ${path.relative(repoRoot, outPath)} (${(buf.length / 1024).toFixed(1)} KB)`)
}

async function loginAs(cdp, baseUrl, username, password, portal, locale, theme) {
  await cdp.send('Page.navigate', { url: `${baseUrl}/login` })
  await sleep(600)
  await cdp.eval(`(async () => {
    localStorage.setItem('teamboard_locale', ${JSON.stringify(locale)});
    localStorage.setItem('teamboard_theme', ${JSON.stringify(theme)});
    localStorage.setItem('teamboard_portal', ${JSON.stringify(portal)});
    await fetch('/api/auth/logout', { method: 'POST', credentials: 'same-origin' }).catch(() => {});
    const res = await fetch('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin',
      body: JSON.stringify({ username: ${JSON.stringify(username)}, password: ${JSON.stringify(password)} }),
    });
    if (!res.ok) throw new Error('Login failed: ' + res.status + ' ' + await res.text());
    return true;
  })()`)
}

async function main() {
  const args = parseArgs(process.argv.slice(2))
  if (!existsSync(args.binary)) {
    throw new Error(`TeamBoard binary not found at ${args.binary}. Build it first (go build -o bin/teamboard ./cmd/server).`)
  }
  const chromePath = findChrome(args.chrome)
  mkdirSync(args.out, { recursive: true })

  const tmpDir = mkdtempSync(path.join(os.tmpdir(), 'teamboard-shots-'))
  const dbPath = path.join(tmpDir, 'teamboard.db')
  const uploadDir = path.join(tmpDir, 'uploads')
  const chromeProfile = path.join(tmpDir, 'chrome-profile')
  const appPort = await getFreePort()
  const cdpPort = await getFreePort()
  const baseUrl = `http://127.0.0.1:${appPort}`

  const env = {
    ...process.env,
    APP_ENV: 'development',
    HOST: '127.0.0.1',
    PORT: String(appPort),
    DB_DRIVER: 'sqlite',
    SQLITE_DB_PATH: dbPath,
    BACKUP_DIR: path.join(tmpDir, 'backups'),
    UPLOAD_DIR: uploadDir,
    BACKUP_ENABLED: 'false',
    COOKIE_SECURE: 'false',
    SECRET_KEY: randomBytes(32).toString('hex'),
  }

  let serverProc = null
  let chromeProc = null
  let cdp = null

  try {
    console.log(`[screenshot] Seeding isolated demo database...`)
    const seedRes = spawnSync(args.binary, ['seed-demo'], { cwd: tmpDir, env, encoding: 'utf8' })
    if (seedRes.status !== 0) {
      throw new Error(`seed-demo failed (${seedRes.status}): ${seedRes.stderr || seedRes.stdout}`)
    }

    console.log(`[screenshot] Starting TeamBoard on ${baseUrl}...`)
    serverProc = spawn(args.binary, ['serve'], { cwd: tmpDir, env, stdio: ['ignore', 'pipe', 'pipe'] })
    await waitForHttp(`${baseUrl}/api/readyz`, 20000)

    console.log(`[screenshot] Launching headless browser (${path.basename(chromePath)})...`)
    chromeProc = spawn(chromePath, [
      '--headless=new',
      '--disable-gpu',
      '--no-sandbox',
      '--disable-dev-shm-usage',
      '--hide-scrollbars',
      `--window-size=${args.width},${args.height}`,
      `--remote-debugging-port=${cdpPort}`,
      `--user-data-dir=${chromeProfile}`,
      'about:blank',
    ], { stdio: 'ignore' })

    const targetsRes = await waitForHttp(`http://127.0.0.1:${cdpPort}/json/list`, 15000)
    const targets = await targetsRes.json()
    const pageTarget = targets.find((t) => t.type === 'page' && t.webSocketDebuggerUrl)
    if (!pageTarget) {
      throw new Error('Could not locate Chromium page target via CDP')
    }

    cdp = new CDPClient(pageTarget.webSocketDebuggerUrl)
    await cdp.send('Page.enable')
    await cdp.send('Runtime.enable')
    await cdp.send('Emulation.setEmulatedMedia', {
      features: [{ name: 'prefers-color-scheme', value: args.theme }],
    })

    const suffix = args.theme === 'light' ? 'light' : 'dark'

    // 1. Workspace Lead shots (Today/Inbox + Project Progress & Milestones)
    await loginAs(cdp, baseUrl, 'demo_lead', 'DemoPass123!', 'workspace', args.locale, args.theme)
    await captureRoute(cdp, baseUrl, '/dashboard', path.join(args.out, `dashboard-${suffix}.png`), args.width, args.height)
    await captureRoute(cdp, baseUrl, '/progress', path.join(args.out, `progress-${suffix}.png`), args.width, args.height)

    // 2. Dedicated Admin Console shots (Global Overview + Approval Templates)
    await loginAs(cdp, baseUrl, 'demo_admin', 'DemoPass123!', 'admin', args.locale, args.theme)
    await captureRoute(cdp, baseUrl, '/admin/overview', path.join(args.out, `admin-overview-${suffix}.png`), args.width, args.height)
    await captureRoute(cdp, baseUrl, '/admin/templates', path.join(args.out, `admin-templates-${suffix}.png`), args.width, args.height)

    console.log(`[screenshot] All 4 screenshots captured successfully (${args.locale}, ${args.theme}).`)
  } finally {
    if (cdp) cdp.close()
    if (chromeProc && !chromeProc.killed) chromeProc.kill('SIGKILL')
    if (serverProc && !serverProc.killed) serverProc.kill('SIGKILL')
    await sleep(300)
    try { rmSync(tmpDir, { recursive: true, force: true }) } catch { /* ignore */ }
  }
}

main().catch((err) => {
  console.error('[screenshot] ERROR:', err.message || err)
  process.exit(1)
})
