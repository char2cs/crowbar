import { mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { Agent } from '../computer/agent.mjs'
import { Household } from '../computer/household.mjs'
import { DriverLink } from '../driver/link.mjs'
import { Phone } from '../driver/phone.mjs'
import { Film } from '../film/film.mjs'
import { DriverRun } from '../simulator/driver-run.mjs'
import { playWithin } from './limit.mjs'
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
    const computers = []
    const makeComputer = () => {
      const made = this.makeComputer()
      computers.push(made)
      return made
    }
    const computer = makeComputer()
    const scene = { ...this.sceneWith(computer, folder), makeComputer }
    try {
      await this.renew(scene)
      await this.set(scene)
      await playWithin(scene.phone, { minutes: flow.minutes, run: () => flow.run(scene) })
      return { ok: true }
    } catch (error) {
      const { log } = this.driver
      const story = await reportFailure({ folder, error, scene, log })
      computer.keepLogs(join(folder, 'computer'))
      return { ok: false, story }
    } finally {
      for (const made of computers)
        await made.close({ keep: false }).catch((error) => this.warnings.add(error.message))
    }
  }

  sceneWith(computer, folder) {
    const { simulator, phone, built } = this
    phone.said = []
    const film = (name) => {
      mkdirSync(folder, { recursive: true })
      return new Film(simulator.udid, join(folder, `${name}.mp4`))
    }
    return {
      simulator,
      phone,
      computer,
      folder,
      film,
      install: () => simulator.installAnew(built.app),
    }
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

  async renew(scene) {
    if (!this.phone.link.gone) return
    await this.driver.finish()
    await this.simulator.endDriver().catch(() => {})
    await this.simulator.endApp().catch(() => {})
    await this.drive()
    scene.phone = this.phone
  }

  async close() {
    await this.driver?.finish()
  }
}
