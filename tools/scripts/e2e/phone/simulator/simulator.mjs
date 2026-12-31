import { cpSync, existsSync } from 'node:fs'
import { join } from 'node:path'
import { tool } from './tool.mjs'

export const BUNDLE = 'software.rabbyte.crowbar'
const DRIVER = `${BUNDLE}.flows.xctrunner`
const SCHEME = 'crowbar'
const ASKS_FIRST = 'com.apple.launchservices.schemeapproval'
const OPENER = 'com.apple.CoreSimulator.CoreSimulatorBridge'
const KEYBOARD = 'com.apple.keyboard.preferences'
const STATE = 'Library/Application Support/Crowbar'
const ASKED = ['camera', 'photos']
const SAMPLED_SECONDS = '2'
const USUAL = { look: 'light', text: 'large', reducesMotion: false }

const LIMIT_MS = 60_000
const BOOT_LIMIT_MS = 10 * LIMIT_MS

const within = (limit, ...args) =>
  tool('xcrun', ['simctl', ...args], { signal: AbortSignal.timeout(limit) })
const simctl = (...args) => within(LIMIT_MS, ...args)

export class Simulator {
  constructor({ udid, name }) {
    this.udid = udid
    this.name = name
    this.family = familyOf(name)
  }

  async boot() {
    await within(BOOT_LIMIT_MS, 'bootstatus', this.udid, '-b')
    await this.prefer(KEYBOARD, 'AutomaticMinimizationEnabled', '-bool', 'NO')
    await this.prefer(ASKS_FIRST, `${OPENER}-->${SCHEME}`, '-string', BUNDLE)
  }

  prefer(domain, name, ...value) {
    return simctl('spawn', this.udid, 'defaults', 'write', domain, name, ...value)
  }

  async installAnew(app) {
    await simctl('uninstall', this.udid, BUNDLE)
    await simctl('keychain', this.udid, 'reset')
    await within(BOOT_LIMIT_MS, 'install', this.udid, app)
    for (const service of ASKED) await simctl('privacy', this.udid, 'reset', service, BUNDLE)
  }

  open(link) {
    return simctl('openurl', this.udid, link)
  }

  async wear({ look, text, reducesMotion } = USUAL) {
    if (look) await simctl('ui', this.udid, 'appearance', look)
    if (text) await simctl('ui', this.udid, 'content_size', text)
    if (reducesMotion === undefined) return
    const name = 'ReduceMotionEnabled'
    await this.prefer('com.apple.Accessibility', name, '-bool', String(reducesMotion))
  }

  async pid() {
    const running = await simctl('spawn', this.udid, 'launchctl', 'list')
    return pidIn(running)
  }

  endApp() {
    return simctl('terminate', this.udid, BUNDLE)
  }

  endDriver() {
    return simctl('terminate', this.udid, DRIVER)
  }

  async sample(file) {
    const pid = await this.pid()
    if (!pid) throw new Error('the app does not run any more')
    const args = [String(pid), SAMPLED_SECONDS, '-file', file]
    return tool('sample', args, { signal: AbortSignal.timeout(LIMIT_MS) })
  }

  picture(file) {
    return simctl('io', this.udid, 'screenshot', file)
  }

  async keepState(folder) {
    const home = (await simctl('get_app_container', this.udid, BUNDLE, 'data')).trim()
    const state = join(home, STATE)
    if (existsSync(state)) cpSync(state, folder, { recursive: true })
  }
}

export async function findSimulator({ udid, family }) {
  const listed = JSON.parse(await simctl('list', 'devices', 'available', '-j'))
  const found = chosenFrom(listed, { udid, family })
  if (found) return new Simulator(found)
  throw new Error(`no simulator here is ${udid ?? `an ${family}`}; see xcrun simctl list devices`)
}

export function chosenFrom({ devices }, { udid, family }) {
  const newest = Object.keys(devices)
    .filter((runtime) => runtime.includes('SimRuntime.iOS-'))
    .toSorted((one, other) => versionOf(other) - versionOf(one))
  const all = newest.flatMap((runtime) => devices[runtime])
  if (udid) return all.find((device) => device.udid === udid)
  const fitting = all.filter((device) => familyOf(device.name) === family)
  return fitting.find((device) => device.state === 'Booted') ?? fitting[0]
}

export function pidIn(running) {
  const line = running.split('\n').find((one) => one.includes(`UIKitApplication:${BUNDLE}[`))
  const pid = Number.parseInt(line ?? '', 10)
  return Number.isNaN(pid) ? null : pid
}

const familyOf = (name) => (name.startsWith('iPad') ? 'iPad' : 'iPhone')

function versionOf(runtime) {
  const [major, minor = 0] = runtime.split('iOS-')[1].split('-').map(Number)
  return major * 100 + minor
}
