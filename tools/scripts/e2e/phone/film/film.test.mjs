import { afterAll, beforeAll, expect, test } from 'bun:test'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { tool } from '../simulator/tool.mjs'
import { Film } from './film.mjs'

const [WIDTH, HEIGHT, FRAMES, SPEED, BEHIND] = [300, 600, 20, 10, 24]
let folder
let film

beforeAll(async () => {
  folder = mkdtempSync(join(tmpdir(), 'crowbar-film-'))
  film = new Film('none', join(folder, 'slide.mp4'))
  const color = (name, height) => ['-f', 'lavfi', '-i', `color=${name}:s=${WIDTH}x${height}:r=60`]
  const moved =
    `[0][1]overlay=x='n*${SPEED}':y=0[upper];` +
    `[upper][2]overlay=x='max(0,n*${SPEED}-${BEHIND})':y=${HEIGHT / 2}`
  await tool('ffmpeg', [
    ...['-v', 'error', ...color('gray', HEIGHT)],
    ...[...color('white', HEIGHT / 2), ...color('white', HEIGHT / 2)],
    ...['-filter_complex', moved, '-frames:v', String(FRAMES), '-pix_fmt', 'yuv420p', film.file],
  ])
})

afterAll(() => rmSync(folder, { recursive: true, force: true }))

test('a web page that follows late is found in a film', async () => {
  const trails = await film.trails({ ours: 50, web: 150, points: WIDTH / 3 })
  expect(trails).toHaveLength(FRAMES)
  expect(Math.max(...trails)).toBe(BEHIND / 3)
})
