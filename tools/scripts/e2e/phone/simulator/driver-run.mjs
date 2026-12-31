import { spawn } from 'node:child_process'
import { createWriteStream } from 'node:fs'
import { ended } from './tool.mjs'

const FIRMER = ['SIGTERM', 'SIGKILL']
const SPARE_MS = 20_000
const PORT = 'TEST_RUNNER_CROWBAR_FLOW_PORT'

export class DriverRun {
  constructor({ run, udid, link, log, spare = SPARE_MS }) {
    this.spare = spare
    this.args = ['-xctestrun', run, '-destination', `id=${udid}`, '-only-testing:FlowTests']
    this.link = link
    this.log = log
    this.child = null
    this.over = null
  }

  async start() {
    const port = await this.link.listen()
    const child = spawn('xcodebuild', ['test-without-building', ...this.args], {
      env: { ...process.env, [PORT]: String(port) },
      stdio: ['ignore', 'pipe', 'pipe'],
    })
    this.child = child
    const kept = createWriteStream(this.log)
    child.stdout.pipe(kept, { end: false })
    child.stderr.pipe(kept, { end: false })
    ended(child).then(
      () => kept.end(),
      () => kept.end(),
    )
    this.over = left(child).then(
      (code) => this.link.lose(`xcodebuild ended with ${code}; see ${this.log}`),
      (error) => this.link.lose(`xcodebuild did not start: ${error.message}`),
    )
    await this.link.connected
  }

  async finish() {
    const { child, link, spare } = this
    if (link.gone) child?.kill(FIRMER[0])
    link.close()
    const limits = FIRMER.map((signal, at) =>
      setTimeout(() => child?.kill(signal), spare * (at + 1)),
    )
    await this.over
    limits.forEach(clearTimeout)
  }
}

function left(child) {
  return new Promise((resolve, reject) => {
    child.once('error', reject)
    child.once('exit', (code, signal) => resolve(code ?? signal))
  })
}
