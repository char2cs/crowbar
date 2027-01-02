#!/usr/bin/env bun
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { createSpace, enableStubProviderAlone } from './lib/fixture.mjs'
import { Instance, REPO_ROOT } from './lib/instance.mjs'
import subagent from './scenarios/subagent.mjs'
import codexOrder from './scenarios/codex-order.mjs'
import workingLine from './scenarios/working-line.mjs'
import permissionFrame from './scenarios/permission-frame.mjs'
import threadSwitch from './scenarios/thread-switch.mjs'
import dockKeyboard from './scenarios/dock-keyboard.mjs'
import narrowTable from './scenarios/narrow-table.mjs'
import editRaisesKeyboard from './scenarios/edit-raises-keyboard.mjs'
import fullMessage from './scenarios/full-message.mjs'
import plainDock from './scenarios/plain-dock.mjs'
import unbrokenWave from './scenarios/unbroken-wave.mjs'
import typedBytes from './scenarios/typed-bytes.mjs'

const SCENARIOS = [
  subagent,
  codexOrder,
  workingLine,
  permissionFrame,
  threadSwitch,
  narrowTable,
  fullMessage,
  plainDock,
  typedBytes,
  dockKeyboard,
  editRaisesKeyboard,
  unbrokenWave,
]

const flags = Object.fromEntries(
  process.argv.slice(2).map((arg) => {
    const [key, value = 'true'] = arg.replace(/^--/, '').split('=')
    return [key, value]
  }),
)
const only = flags.only ? flags.only.split(',') : null
const selected = SCENARIOS.filter((s) => !only || only.includes(s.name))
if (only && selected.length !== only.length) {
  throw new Error(`unknown scenario in --only; known: ${SCENARIOS.map((s) => s.name).join(', ')}`)
}

const artifacts = join(
  REPO_ROOT,
  'tools/scripts/e2e/artifacts',
  new Date().toISOString().replace(/[:.]/g, '-'),
)
const inst = new Instance()
const results = []
let exitCode = 0

try {
  console.log(`e2e: home=${inst.home} origin=http://localhost:${inst.devPort}`)
  await inst.start()
  await inst.daemon.waitHealthy()
  await enableStubProviderAlone(inst.daemon)
  const landing = await createSpace(inst.daemon, inst.runDir, 'landing')
  await inst.launchApp(`#/ide/${landing}`)
  const ctx = {
    home: inst.home,
    space: (name) => createSpace(inst.daemon, inst.runDir, name),
    daemon: inst.daemon,
    d: {
      eval: (...args) => inst.driver.eval(...args),
      until: (...args) => inst.driver.until(...args),
      press: (...args) => inst.driver.press(...args),
      type: (...args) => inst.driver.type(...args),
      strike: (key) => inst.driver.strike(key),
      picture: () => inst.driver.picture(),
    },
  }
  for (const scenario of selected) {
    const started = Date.now()
    try {
      await scenario.run(ctx)
      results.push({ name: scenario.name, ok: true, ms: Date.now() - started })
      console.log(`  PASS ${scenario.name} (${Date.now() - started}ms)`)
    } catch (err) {
      exitCode = 1
      results.push({
        name: scenario.name,
        ok: false,
        ms: Date.now() - started,
      })
      console.log(`  FAIL ${scenario.name}\n${String(err.stack ?? err).replace(/^/gm, '    ')}`)
      mkdirSync(artifacts, { recursive: true })
      await inst.driver
        ?.screenshot(join(artifacts, `${scenario.name}.png`))
        .catch((e) => console.log(`    (no screenshot: ${e.message})`))
    }
  }
} catch (err) {
  exitCode = 1
  console.log(`e2e setup failed: ${err.stack ?? err}`)
  mkdirSync(artifacts, { recursive: true })
  await inst.driver?.screenshot(join(artifacts, 'setup.png')).catch(() => {})
} finally {
  await inst.teardown({ keep: exitCode !== 0 || flags.keep === 'true' })
}

const failed = results.filter((r) => !r.ok).length
console.log(
  `e2e: ${results.length - failed}/${results.length} scenarios passed${exitCode ? ` (logs and screenshots kept: ${inst.runDir}, ${artifacts})` : ''}`,
)
process.exit(exitCode)
