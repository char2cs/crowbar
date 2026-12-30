import { join } from 'node:path'
import { enableStubProviderAlone } from '../../lib/fixture.mjs'
import { Instance, freePort } from '../../lib/instance.mjs'
import { Detour } from './detour.mjs'
import { News } from './news.mjs'
import { Signal } from './signal.mjs'

const LISTENING = 'daemon: listening'

export class Computer extends Instance {
  constructor() {
    super()
    this.devicePort = freePort()
    this.detour = new Detour(this.devicePort)
    this.output = new Signal()
  }

  daemonTags() {
    return `${super.daemonTags()} gitBundle`
  }

  async start() {
    this.startDaemon()
    await this.ready()
    await this.daemon.put('/v1/access', {
      enabled: true,
      address: `0.0.0.0:${this.devicePort}`,
    })
    await enableStubProviderAlone(this.daemon)
    await this.detour.open()
  }

  startDaemonProcess() {
    super.startDaemonProcess()
    this.said = ''
    this.daemonProc.stdout.on('data', (text) => this.listen(text))
    this.daemonProc.stderr.on('data', (text) => this.listen(text))
    this.daemonProc.once('exit', () => this.output.ring())
  }

  listen(text) {
    this.said += text
    this.output.ring()
  }

  async ready() {
    const { daemonProc } = this
    const isSettled = () => this.said.includes(LISTENING) || daemonProc.exitCode !== null
    await this.output.until('listen', isSettled, 60_000)
    if (daemonProc.exitCode !== null) throw new Error(`the daemon ended: ${this.said}`)
    this.news = new News(`http://127.0.0.1:${this.apiPort}`)
    await this.news.follow('spaces')
  }

  async sleep() {
    await this.detour.cut()
    this.news.close()
    const ended = new Promise((resolve) => this.daemonProc.once('exit', resolve))
    this.daemonProc.kill('SIGTERM')
    await ended
  }

  async wake(port) {
    this.startDaemonProcess()
    await this.ready()
    await this.detour.comeBack(port)
  }

  code() {
    return this.daemon.post('/v1/pair/code')
  }

  async link(ports = [this.detour.port]) {
    return linkTo(ports, await this.code())
  }

  devices() {
    return this.daemon.get('/v1/clients')
  }

  async forgetDevices() {
    for (const device of await this.devices())
      if (!device.revokedAt) await this.daemon.remove(`/v1/clients/${device.id}`)
  }

  async close({ keep }) {
    this.news?.close()
    await this.detour.cut()
    await this.teardown({ keep })
  }

  get folder() {
    return join(this.runDir, 'projects')
  }
}

export function linkTo(ports, { link }) {
  const [start, query] = link.split('?')
  const kept = query.split('&').filter((part) => !part.startsWith('a='))
  const addresses = ports.map((port) => `a=127.0.0.1:${port}`)
  return `${start}?${[...addresses, ...kept].join('&')}`
}
