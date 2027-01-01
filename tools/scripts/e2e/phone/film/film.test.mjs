import { afterAll, beforeAll, expect, test } from 'bun:test'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { tool } from '../simulator/tool.mjs'
import { Film, lightOf } from './film.mjs'

const WORDS = [
  [30, 6],
  [44, 15],
  [70, 9],
]
const STILL = 3
const [WIDTH, HEIGHT, FRAMES, SPEED, BEHIND] = [300, 600, 20, 10, 24]
let folder
let film

beforeAll(async () => {
  folder = mkdtempSync(join(tmpdir(), 'crowbar-film-'))
  film = new Film('none', join(folder, 'slide.mp4'))
  const color = (name, height) => ['-f', 'lavfi', '-i', `color=${name}:s=${WIDTH}x${height}:r=60`]
  const words = WORDS.map(([x, w]) => `drawbox=x=${x}:y=0:w=${w}:h=ih:color=black:t=fill`).join()
  const moved =
    `[1]${words}[title];[2]${words}[text];` +
    `[0][title]overlay=x='max(0,n-${STILL})*${SPEED}':y=0[upper];` +
    `[upper][text]overlay=x='max(0,(n-${STILL})*${SPEED}-${BEHIND})':y=${HEIGHT / 2}`
  await tool('ffmpeg', [
    ...['-v', 'error', ...color('gray', HEIGHT)],
    ...[...color('white', HEIGHT / 2), ...color('white', HEIGHT / 2)],
    ...['-filter_complex', moved, '-frames:v', String(FRAMES), '-pix_fmt', 'yuv420p', film.file],
  ])
})

afterAll(() => rmSync(folder, { recursive: true, force: true }))

test('a web page that follows late is found in a film', async () => {
  const words = { x: 8, width: 20, height: 20 }
  const places = { ours: { ...words, y: 40 }, web: { ...words, y: 140 } }
  const trails = await film.trails({ ...places, points: WIDTH / 3 })
  expect(trails).toHaveLength(FRAMES)
  expect(trails[0]).toMatchObject({ ours: 0, web: 0 })
  expect(Math.max(...trails.map((trail) => trail.apart))).toBeCloseTo(BEHIND / 3)
})

test('one frame of a film is kept as a picture', async () => {
  const frames = [0, FRAMES - 1]
  const lights = await Promise.all(frames.map(async (at) => lightOf(await film.picture(at))))
  expect(lights[0]).toBeGreaterThan(lights[1] + SPEED)
})

test('the film says when the picture came that stays', async () => {
  const stands = join(folder, 'opening.mp4')
  const grown = `[0][1]overlay=x=0:y=0:enable='gte(n,6)'[a];[a][2]overlay=x=0:y=0:enable='gte(n,24)'`
  const color = (name) => ['-f', 'lavfi', '-i', `color=${name}:s=${WIDTH}x${HEIGHT}:r=60`]
  const colors = ['gray', 'black', 'white'].flatMap(color)
  const made = ['-filter_complex', grown, '-frames:v', '40', '-pix_fmt', 'yuv420p', stands]
  await tool('ffmpeg', ['-v', 'error', ...colors, ...made])
  const seconds = await new Film('none', stands).opening({ middle: 50, points: WIDTH / 3 })
  expect(seconds).toBeCloseTo(18 / 60, 2)
})

test.each([
  ['white', 255],
  ['black', 0],
])('a %s picture has the light %p', async (name, light) => {
  const picture = join(folder, `${name}.png`)
  const color = ['-f', 'lavfi', '-i', `color=${name}:s=40x60`]
  await tool('ffmpeg', ['-v', 'error', '-y', ...color, '-frames:v', '1', picture])
  expect(Math.abs((await lightOf(picture)) - light)).toBeLessThan(3)
})
