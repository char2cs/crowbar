import { spawn } from 'node:child_process'
import { ended, tool } from '../simulator/tool.mjs'
import { Signal } from '../computer/signal.mjs'
import { trailsIn } from './trail.mjs'

const BEGUN = 'Recording started'
const BAND_POINTS = 14

export class Film {
  constructor(udid, file) {
    this.file = file
    this.args = ['simctl', 'io', udid, 'recordVideo', '--codec=h264', '--force', file]
    this.output = new Signal()
    this.said = ''
  }

  async start() {
    this.camera = spawn('xcrun', this.args, { stdio: ['ignore', 'pipe', 'pipe'] })
    this.over = ended(this.camera).finally(() => this.output.ring())
    this.over.catch(() => {})
    for (const stream of [this.camera.stdout, this.camera.stderr])
      stream.on('data', (text) => this.listen(text))
    const isSettled = () => this.said.includes(BEGUN) || this.camera.exitCode !== null
    await this.output.until('film the simulator', isSettled)
    if (this.camera.exitCode !== null) throw new Error(`nothing is filmed: ${this.said}`)
  }

  listen(text) {
    this.said += text
    this.output.ring()
  }

  async stop() {
    this.camera.kill('SIGINT')
    await this.over
  }

  async trails({ ours, web, points }) {
    const size = await sizeOf(this.file)
    const scale = size.width / points
    const rows = Math.round(BAND_POINTS * scale)
    const bands = [ours, web].map((middle) => ({
      rows,
      top: Math.round(middle * scale - rows / 2),
    }))
    const films = await Promise.all(bands.map((band) => bandOf(this.file, band)))
    return trailsIn(...films, { width: size.width, rows, scale })
  }
}

export async function sizeOf(file) {
  const wanted = ['-select_streams', 'v:0', '-show_entries', 'stream=width,height', '-of', 'json']
  const { streams } = JSON.parse(await tool('ffprobe', ['-v', 'error', ...wanted, file]))
  return streams[0]
}

export function bandOf(file, { rows, top }) {
  const cut = `format=gray,crop=iw:${rows}:0:${top}:exact=1`
  const raw = ['-fps_mode', 'passthrough', '-f', 'rawvideo', '-pix_fmt', 'gray', 'pipe:1']
  return tool('ffmpeg', ['-v', 'error', '-i', file, '-vf', cut, ...raw], { take: 'bytes' })
}
