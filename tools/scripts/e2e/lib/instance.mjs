import { spawn, spawnSync } from 'node:child_process'
import { createWriteStream, existsSync, mkdtempSync, realpathSync, rmSync } from 'node:fs'
import { homedir, tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { CdpDriver } from './cdp.mjs'
import { daemonClient } from './daemon.mjs'
import { installStubProvider } from './stub-provider.mjs'
import { until } from './wait.mjs'

export const REPO_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '../../../..')
const TOOL_PATH = [
  join(homedir(), '.bun/bin'),
  join(homedir(), '.cargo/bin'),
  join(homedir(), '.rustup/toolchains/stable-aarch64-apple-darwin/bin'),
  process.env.PATH,
].join(':')
const PLATFORM_CHROME =
  process.platform === 'darwin'
    ? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
    : '/usr/bin/chromium'
const CHROME = process.env.CROWBAR_E2E_CHROME ?? PLATFORM_CHROME
const SANDBOX_ARGS =
  process.platform === 'linux' && process.getuid?.() === 0 ? ['--no-sandbox'] : []

export function freePort() {
  const server = Bun.listen({
    hostname: '127.0.0.1',
    port: 0,
    socket: { data() {} },
  })
  const { port } = server
  server.stop(true)
  return port
}

function alive(pid) {
  try {
    process.kill(pid, 0)
    return true
  } catch {
    return false
  }
}

function killGroup(child, signal) {
  try {
    process.kill(-child.pid, signal)
  } catch {}
}

function onceExited(child) {
  if (child.exitCode !== null || child.signalCode !== null) return Promise.resolve()
  return new Promise((resolveExit) => {
    child.once('exit', resolveExit)
    const timer = setTimeout(() => killGroup(child, 'SIGKILL'), 15_000)
    child.once('exit', () => clearTimeout(timer))
  })
}

export class Instance {
  constructor() {
    this.runDir = realpathSync(mkdtempSync(join(tmpdir(), 'crowbar-e2e-')))
    this.home = join(this.runDir, 'home')
    this.devPort = freePort()
    this.apiPort = freePort()
    this.daemon = null
    this.driver = null
    this.vite = null
    this.daemonProc = null
    const prod = join(homedir(), '.crowbar')
    if (this.home === prod || this.home.startsWith(prod + '/')) {
      throw new Error('refusing to run against the production Crowbar home')
    }
  }

  env(extra = {}) {
    return {
      ...process.env,
      PATH: TOOL_PATH,
      CROWBAR_HOME: this.home,
      CROWBAR_DEV_PORT: String(this.devPort),
      ...extra,
    }
  }

  spawnLogged(name, command, args, cwd, extraEnv, input = 'ignore') {
    const log = createWriteStream(join(this.runDir, `${name}.log`))
    const child = spawn(command, args, {
      cwd,
      env: this.env(extraEnv),
      detached: true,
      stdio: [input, 'pipe', 'pipe'],
    })
    child.stdout.pipe(log)
    child.stderr.pipe(log)
    return child
  }

  sh(command, args, cwd, extraEnv) {
    const done = spawnSync(command, args, {
      cwd,
      env: this.env(extraEnv),
      encoding: 'utf8',
    })
    if (done.status !== 0) throw new Error(`${command} ${args.join(' ')} failed:\n${done.stderr}`)
  }

  async start() {
    this.startDaemon()
    await this.startPages()
  }

  startDaemon() {
    installStubProvider(this.home, this.runDir)
    this.buildDaemon()
    this.daemon = daemonClient(`http://127.0.0.1:${this.apiPort}`)
    this.startDaemonProcess()
  }

  buildDaemon(target = {}) {
    this.sh('make', ['witbind'], join(REPO_ROOT, 'api'))
    this.sh(
      'go',
      ['build', '-tags', this.daemonTags(), '-o', this.daemonBin(), './cmd/crowbar'],
      join(REPO_ROOT, 'api'),
      target,
    )
  }

  async startPages() {
    this.vite = this.spawnLogged(
      'vite',
      'bunx',
      ['vite', '--port', String(this.devPort), '--strictPort'],
      join(REPO_ROOT, 'app/panes'),
      { VITE_API_URL: `http://127.0.0.1:${this.apiPort}` },
    )
    await until(
      'the Vite dev server',
      async () => (await fetch(`http://localhost:${this.devPort}/`)).ok,
      {
        timeout: 60_000,
      },
    )
  }

  daemonBin() {
    return join(this.runDir, 'crowbar-daemon')
  }

  startDaemonProcess() {
    this.daemonProc = this.spawnDaemon(`daemon-${Date.now()}`)
  }

  spawnDaemon(name) {
    return this.spawnLogged(
      name,
      this.daemonBin(),
      ['serve', '--host', `tcp://127.0.0.1:${this.apiPort}`],
      this.runDir,
      this.daemonEnv(),
    )
  }

  daemonTags() {
    return 'noEmbed'
  }

  daemonEnv() {
    return {
      HOME: join(this.runDir, 'user-home'),
      PATH: `${join(this.runDir, 'bin')}:/usr/bin:/bin`,
    }
  }

  async launchApp(route) {
    this.chrome = this.spawnLogged(
      `chrome-${Date.now()}`,
      CHROME,
      [
        '--headless=new',
        ...SANDBOX_ARGS,
        `--remote-debugging-port=${(this.debugPort ??= freePort())}`,
        `--user-data-dir=${join(this.runDir, 'chrome')}`,
        '--window-size=1500,950',
        '--no-first-run',
        '--disable-background-timer-throttling',
        'about:blank',
      ],
      this.runDir,
    )
    this.driver = null
    await this.daemon.waitHealthy()
    return this.openPage(route)
  }

  async openPage(route) {
    this.driver = await CdpDriver.attach(
      this.debugPort,
      `http://localhost:${this.devPort}/${route}`,
    )
    await this.waitShell()
  }

  async waitShell() {
    await this.driver.until(
      'the app shell to mount with its providers listed',
      () =>
        !!document.querySelector('[data-slot="sidebar-wrapper"] [data-workspace-slot]') &&
        !!document.querySelector('[data-testid="agent-selection-picker"]')?.textContent.trim(),
      null,
      { timeout: 60_000 },
    )
  }

  async stopApp() {
    this.driver?.close()
    this.driver = null
    const proc = this.chrome
    this.chrome = null
    if (proc) {
      killGroup(proc, 'SIGTERM')
      await onceExited(proc)
    }
  }

  async relaunchApp(route) {
    await this.driver.closeTab()
    return this.openPage(route)
  }

  async daemonPid() {
    return (await this.daemon.health())?.data?.pid ?? null
  }

  async teardown({ keep }) {
    const pid = await this.daemonPid().catch(() => null)
    try {
      await this.stopApp()
    } catch {
      if (this.chrome) killGroup(this.chrome, 'SIGKILL')
    }
    if (pid && alive(pid)) process.kill(pid, 'SIGTERM')
    if (this.vite) killGroup(this.vite, 'SIGTERM')
    if (!keep && existsSync(this.runDir)) rmSync(this.runDir, { recursive: true, force: true })
  }
}
