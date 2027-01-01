import { spawn } from 'node:child_process'
import { ended, tool } from '../simulator/tool.mjs'
import { Signal } from '../computer/signal.mjs'
import { openingIn } from './opening.mjs'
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
    this.camera = spawn('xcrun', this.args, {
      stdio: ['ignore', 'pipe', 'pipe'],
    })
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

  async opening({ middle, points }) {
    const size = await sizeOf(this.file)
    const scale = size.width / points
    const rows = Math.round(BAND_POINTS * scale)
    const band = { rows, top: Math.round(middle * scale - rows / 2) }
    const [film, times] = await Promise.all([bandOf(this.file, band), timesOf(this.file)])
    return openingIn(film, { size: size.width * rows, times })
  }

  async trails({ ours, web, points }) {
    const size = await sizeOf(this.file)
    const scale = size.width / points
    const rows = Math.round(BAND_POINTS * scale)
    const places = [ours, web]
    const films = await Promise.all(
      places.map(({ y, height }) => {
        const top = Math.round((y + height / 2) * scale - rows / 2)
        return bandOf(this.file, { rows, top })
      }),
    )
    const spans = places.map(({ x, width }) => ({
      from: Math.round(x * scale),
      to: Math.round((x + width) * scale),
    }))
    return trailsIn(films, { width: size.width, rows, scale, spans })
  }

  async picture(frame) {
    const file = `${this.file}-${frame}.png`
    const one = ['-vf', `select=eq(n\\,${frame})`, '-frames:v', '1', '-update', '1']
    await tool('ffmpeg', ['-v', 'error', '-y', '-i', this.file, ...one, file])
    return file
  }
}

export async function sizeOf(file) {
  const wanted = ['-select_streams', 'v:0', '-show_entries', 'stream=width,height', '-of', 'json']
  const { streams } = JSON.parse(await tool('ffprobe', ['-v', 'error', ...wanted, file]))
  return streams[0]
}

export async function timesOf(file) {
  const wanted = ['-select_streams', 'v:0', '-show_entries', 'frame=pts_time', '-of', 'json']
  const { frames } = JSON.parse(await tool('ffprobe', ['-v', 'error', ...wanted, file]))
  return frames.map((frame) => Number(frame.pts_time))
}

export async function lightOf(picture) {
  const one = ['-vf', 'scale=1:1:flags=area,format=gray', '-frames:v', '1']
  const raw = ['-f', 'rawvideo', '-pix_fmt', 'gray', 'pipe:1']
  const args = ['-v', 'error', '-i', picture, ...one, ...raw]
  return (await tool('ffmpeg', args, { take: 'bytes' }))[0]
}

export function bandOf(file, { rows, top }) {
  const cut = `format=gray,crop=iw:${rows}:0:${top}:exact=1`
  const raw = ['-fps_mode', 'passthrough', '-f', 'rawvideo', '-pix_fmt', 'gray', 'pipe:1']
  return tool('ffmpeg', ['-v', 'error', '-i', file, '-vf', cut, ...raw], {
    take: 'bytes',
  })
}
