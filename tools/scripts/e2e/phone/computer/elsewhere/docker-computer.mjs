import { mkdirSync, writeFileSync } from 'node:fs'
import { basename, join } from 'node:path'
import { daemonClient } from '../../../lib/daemon.mjs'
import { REPO_ROOT } from '../../../lib/instance.mjs'
import { installStubProvider } from '../../../lib/stub-provider.mjs'
import { tool } from '../../simulator/tool.mjs'
import { pairWith } from '../access.mjs'
import { Computer } from '../computer.mjs'
import { News } from '../news.mjs'
import { ThisMachine } from '../this-machine.mjs'

const COMPOSE = join(REPO_ROOT, 'tools/docker/docker-compose.yml')
const WITHOUT_PAGES = { CROWBAR_WEB: 'none' }
const SERVICE = 'crowbar'
const CODE = /Pairing code\s+(\d+)/

export const buildImage = () =>
  tool('docker', ['compose', '-f', COMPOSE, 'build'], { env: WITHOUT_PAGES })

export class DockerComputer extends Computer {
  constructor() {
    super()
    this.origin = `https://127.0.0.1:${this.devicePort}`
    this.override = join(this.runDir, 'compose.json')
    this.own = null
    this.machine = new ThisMachine((words) => ['docker', ...this.inService(words)])
  }

  get compose() {
    const project = basename(this.runDir).toLowerCase()
    return ['compose', '-p', project, '-f', COMPOSE, '-f', this.override]
  }

  get settings() {
    return { ...WITHOUT_PAGES, CROWBAR_PORT: `127.0.0.1:${this.devicePort}` }
  }

  startDaemon() {
    installStubProvider(this.home, this.runDir)
    mkdirSync(this.folder, { recursive: true })
    writeFileSync(this.override, JSON.stringify(this.changes()))
    this.startDaemonProcess()
  }

  changes() {
    const service = {
      user: `${process.getuid()}:${process.getgid()}`,
      restart: 'no',
      volumes: [`${this.runDir}:${this.runDir}`],
      environment: {
        ...this.daemonEnv(),
        CROWBAR_HOME: this.home,
        GIT_CONFIG_GLOBAL: join(this.runDir, 'gitconfig'),
        PATH: '/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin',
      },
    }
    return { services: { [SERVICE]: service } }
  }

  spawnDaemon(name) {
    return this.spawnLogged(name, 'docker', [...this.compose, 'up'], this.runDir, this.settings)
  }

  async letDevicesIn() {}

  async listenIn() {
    this.own ??= await pairWith(this.origin, await this.printedCode())
    this.daemon ??= daemonClient(this.origin, this.own.access)
    return new News(this.origin, this.own.access)
  }

  inService(words) {
    return [...this.compose, 'exec', '-T', SERVICE, ...words]
  }

  async printedCode() {
    const printed = await tool('docker', this.inService(['crowbar', 'pair']), {
      env: this.settings,
    })
    return printed.match(CODE)[1]
  }

  async devices() {
    const all = await super.devices()
    return all.filter((device) => device.id !== this.own.clientId)
  }

  async teardown(options) {
    const down = [...this.compose, 'down', '--volumes']
    await tool('docker', down, { env: this.settings })
    await super.teardown(options)
  }
}
