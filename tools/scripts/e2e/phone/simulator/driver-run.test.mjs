import { afterEach, beforeEach, expect, test } from 'bun:test'
import { chmodSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { DriverLink } from '../driver/link.mjs'
import { DriverRun } from './driver-run.mjs'

const PATH = process.env.PATH
const PROGRAM = `#!/usr/bin/env bun
import { connect } from 'node:net'
import { spawn } from 'node:child_process'
const line = connect(process.env.TEST_RUNNER_CROWBAR_FLOW_PORT, '127.0.0.1')
line.resume()
`
const NEVER_CALLS = `#!/bin/sh
exec sleep 30
`
const ENDS = `line.on('end', () => process.exit(0))`
const STAYS = `process.on('SIGTERM', () => {})
setInterval(() => {}, 1000)`
const LEAVES_A_CHILD = `const child = spawn('sleep', ['5'], { stdio: 'inherit' })
await new Promise((resolve) => child.once('spawn', resolve))
${ENDS}`
let folder

beforeEach(() => {
  folder = mkdtempSync(join(tmpdir(), 'crowbar-driver-'))
  process.env.PATH = `${folder}:${PATH}`
})

afterEach(() => {
  process.env.PATH = PATH
  rmSync(folder, { recursive: true, force: true })
})

function driverOf(program, patience) {
  const file = join(folder, 'xcodebuild')
  writeFileSync(file, program)
  chmodSync(file, 0o755)
  const link = new DriverLink()
  const log = join(folder, 'log')
  const run = new DriverRun({ run: 'r', udid: 'u', link, log, spare: 20, patience })
  return { run, link }
}

test.each([
  ['hangs up when it is told', ENDS],
  ['never ends by itself', STAYS],
  ['leaves a child that holds its output', LEAVES_A_CHILD],
])('a driver that %s is finished', async (_, does) => {
  const { run, link } = driverOf(PROGRAM + does)
  await run.start()
  await run.finish()
  expect(link.gone).toBeTruthy()
  expect(run.child.exitCode ?? run.child.signalCode).not.toBeNull()
  expect(readFileSync(join(folder, 'log'), 'utf8')).toBe('')
})

test('a driver that never calls is given up', async () => {
  const { run } = driverOf(NEVER_CALLS, 20)
  await expect(run.start()).rejects.toThrow('the driver did not start in time')
  await run.finish()
  expect(run.child.signalCode).toBe('SIGTERM')
})
