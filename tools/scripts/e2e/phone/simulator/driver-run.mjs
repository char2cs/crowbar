import { spawn } from 'node:child_process'
import { createWriteStream } from 'node:fs'
import { ended } from './tool.mjs'

const PORT = 'TEST_RUNNER_CROWBAR_FLOW_PORT'

export class DriverRun {
  constructor({ run, udid, link, log }) {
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
    this.over = ended(child).then(
      (code) => this.link.lose(`xcodebuild ended with ${code}; see ${this.log}`),
      (error) => this.link.lose(`xcodebuild did not start: ${error.message}`),
    )
    this.over.then(() => kept.end())
    await this.link.connected
  }

  async finish() {
    if (this.link.gone) this.child?.kill('SIGTERM')
    this.link.close()
    await this.over
  }
}
