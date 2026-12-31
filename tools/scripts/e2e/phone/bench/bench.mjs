import { mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { Agent } from '../computer/agent.mjs'
import { Household } from '../computer/household.mjs'
import { DriverLink } from '../driver/link.mjs'
import { Phone } from '../driver/phone.mjs'
import { Film } from '../film/film.mjs'
import { DriverRun } from '../simulator/driver-run.mjs'
import { reportFailure } from './report.mjs'

export class Bench {
  constructor({ simulator, built, folder, makeComputer }) {
    this.simulator = simulator
    this.built = built
    this.folder = join(folder, simulator.family)
    this.makeComputer = makeComputer
    this.driver = null
    this.warnings = new Set()
  }

  async open() {
    mkdirSync(this.folder, { recursive: true })
    await this.simulator.boot()
    await this.drive()
  }

  async drive() {
    const link = new DriverLink()
    const { udid } = this.simulator
    const log = join(this.folder, `driver-${Date.now()}.log`)
    this.driver = new DriverRun({ run: this.built.run, udid, link, log })
    this.phone = new Phone(link, this.warnings)
    await this.driver.start()
  }

  async play(flow) {
    const folder = join(this.folder, flow.name)
    const computer = this.makeComputer()
    const scene = this.sceneWith(computer, folder)
    try {
      await this.set(scene)
      await flow.run(scene)
      return { ok: true }
    } catch (error) {
      const story = await reportFailure({ folder, error, scene })
      computer.keepLogs(join(folder, 'computer'))
      return { ok: false, story }
    } finally {
      await computer.close({ keep: false })
      await this.renew()
    }
  }

  sceneWith(computer, folder) {
    const { simulator, phone, built } = this
    phone.said = []
    const film = (name) => {
      mkdirSync(folder, { recursive: true })
      return new Film(simulator.udid, join(folder, `${name}.mp4`))
    }
    return { simulator, phone, computer, film, install: () => simulator.installAnew(built.app) }
  }

  async set(scene) {
    const { simulator, computer } = scene
    await computer.start()
    scene.agent = new Agent(computer)
    scene.household = new Household(computer, scene.agent)
    await Promise.all([scene.household.moveIn(), this.dress(simulator, scene)])
  }

  async dress(simulator, { install }) {
    await simulator.wear()
    await install()
  }

  async renew() {
    if (!this.phone.link.gone) return
    await this.driver.finish()
    await this.drive()
  }

  async close() {
    await this.driver?.finish()
  }
}
