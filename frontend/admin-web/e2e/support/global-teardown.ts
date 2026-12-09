import { spawnSync } from 'node:child_process'
import { existsSync, readFileSync, rmSync } from 'node:fs'
import { request } from 'node:http'
import { fileURLToPath } from 'node:url'

const STATE_FILE = fileURLToPath(new URL('../../test-results/.e2e-server.json', import.meta.url))
const PORT = Number(process.env.E2E_PORT ?? 5174)

function portAlive(): Promise<boolean> {
  return new Promise((resolve) => {
    const req = request(`http://127.0.0.1:${PORT}/login`, { method: 'GET', timeout: 1200 }, (res) => {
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

function killPid(pid: number): void {
  if (process.platform !== 'win32') {
    try {
      process.kill(-pid, 'SIGKILL')
      return
    } catch {
      // 不是进程组，退化为单进程
    }
  }
  try {
    process.kill(pid, 'SIGKILL')
  } catch {
    // 已退出或无权限，交给下面的兜底
  }
  if (process.platform === 'win32') {
    spawnSync('taskkill', ['/pid', String(pid), '/T', '/F'], { stdio: 'ignore' })
    // 部分受限环境 taskkill 会被拒绝，用 PowerShell 兜底
    spawnSync('powershell', ['-NoProfile', '-Command', `Stop-Process -Id ${pid} -Force -ErrorAction SilentlyContinue`], {
      stdio: 'ignore'
    })
  }
}

/** 结束 globalSetup 拉起的 dev server（复用已有服务时不会有状态文件，不会误杀） */
export default async function globalTeardown(): Promise<void> {
  if (!existsSync(STATE_FILE)) return
  const raw = readFileSync(STATE_FILE, 'utf8')
  rmSync(STATE_FILE, { force: true })

  let pid = 0
  try {
    pid = Number(JSON.parse(raw).pid ?? 0)
  } catch {
    return
  }
  if (!pid) return

  killPid(pid)

  // 等端口释放，最多 5 秒，避免残留 dev server 影响下一次运行
  for (let i = 0; i < 10; i += 1) {
    if (!(await portAlive())) return
    await new Promise((resolve) => setTimeout(resolve, 500))
  }
}
