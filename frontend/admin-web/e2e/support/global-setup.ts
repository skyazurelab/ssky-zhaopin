import { spawn } from 'node:child_process'
import { mkdirSync, writeFileSync } from 'node:fs'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import { request } from 'node:http'

const PORT = Number(process.env.E2E_PORT ?? 5174)
const LOGIN_URL = `http://127.0.0.1:${PORT}/login`
const STATE_FILE = fileURLToPath(new URL('../../test-results/.e2e-server.json', import.meta.url))

function probe(url: string): Promise<boolean> {
  return new Promise((resolve) => {
    const req = request(url, { method: 'GET', timeout: 1500 }, (res) => {
      res.resume()
      resolve(true)
    })
    req.on('error', () => resolve(false))
    req.on('timeout', () => {
      req.destroy()
      resolve(false)
    })
    req.end()
  })
}

/**
 * 自行拉起 vite dev server（而非交给 Playwright webServer）：
 * Windows 下 webServer 关闭流程会等待子进程退出而挂住，这里用 detached + taskkill 兜底。
 */
export default async function globalSetup(): Promise<void> {
  if (await probe(LOGIN_URL)) {
    console.log(`[e2e] 复用已在运行的 dev server：${LOGIN_URL}`)
    return
  }
  if (process.env.E2E_NO_SERVER === '1') {
    throw new Error(`E2E_NO_SERVER=1，但 ${LOGIN_URL} 不可用`)
  }

  const child = spawn(process.execPath, ['node_modules/vite/bin/vite.js', '--port', String(PORT), '--strictPort'], {
    cwd: process.cwd(),
    stdio: 'ignore',
    detached: true,
    env: {
      ...process.env,
      VITE_API_BASE_URL: process.env.E2E_API_BASE_URL ?? 'http://127.0.0.1:8000',
      VITE_TENANT: process.env.E2E_TENANT ?? 'demo'
    }
  })
  child.unref()
  mkdirSync(dirname(STATE_FILE), { recursive: true })
  writeFileSync(STATE_FILE, JSON.stringify({ pid: child.pid, startedAt: new Date().toISOString() }))

  const deadline = Date.now() + 120_000
  while (Date.now() < deadline) {
    if (await probe(LOGIN_URL)) {
      console.log(`[e2e] 已启动 dev server：${LOGIN_URL}`)
      return
    }
    await new Promise((resolve) => setTimeout(resolve, 500))
  }
  throw new Error(`dev server 启动超时：${LOGIN_URL}`)
}
