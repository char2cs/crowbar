import { join } from 'node:path'
import { daemonClient } from '../../../lib/daemon.mjs'
import { stubProviderFiles } from '../../../lib/stub-provider.mjs'
import { freePort } from '../../../lib/instance.mjs'
import { Computer } from '../computer.mjs'
import { SshMachine } from './ssh-machine.mjs'

const HERE = '127.0.0.1'
const TOOLS = '/usr/local/bin:/usr/bin:/bin'

export class SshComputer extends Computer {
  constructor(host) {
    super()
    this.machine = new SshMachine(host, join(this.runDir, 'ssh'))
    this.root = null
    this.there = { api: freePort(), device: freePort() }
  }

  async startDaemon() {
    const { machine } = this
    this.root = await machine.makeRoot()
    this.home = join(this.root, 'home')
    const { program, description } = stubProviderFiles(this.home, this.root)
    for (const { path, text } of [program, description]) await machine.write(path, text)
    await machine.allowToRun(program.path)
    this.buildDaemon(await machine.platform())
    await machine.install(this.program, this.daemonBin())
    this.daemon = daemonClient(`http://${HERE}:${this.apiPort}`)
    this.startDaemonProcess()
  }

  get program() {
    return join(this.root, 'crowbar-daemon')
  }

  spawnDaemon(name) {
    const surroundings = Object.entries(this.daemonEnv()).map((pair) => pair.join('='))
    const serve = [this.program, 'serve', '--host', `tcp://${HERE}:${this.there.api}`]
    const ports = [
      [this.apiPort, this.there.api],
      [this.devicePort, this.there.device],
    ]
    const args = this.machine.whileConnected(ports, 'env', ...surroundings, ...serve)
    return this.spawnLogged(name, 'ssh', args, this.runDir, {}, 'pipe')
  }

  daemonEnv() {
    return {
      HOME: join(this.root, 'user-home'),
      PATH: `${join(this.root, 'bin')}:${TOOLS}`,
      CROWBAR_HOME: this.home,
    }
  }

  letDevicesIn() {
    return super.letDevicesIn(this.there.device)
  }

  askToEnd() {
    this.daemonProc.stdin.end()
  }

  async daemonPid() {
    return null
  }

  async close({ keep }) {
    await this.sleep()
    if (this.root && !keep) await this.machine.remove(this.root)
    if (this.root) await this.machine.hangUp()
    await super.close({ keep })
  }
}
