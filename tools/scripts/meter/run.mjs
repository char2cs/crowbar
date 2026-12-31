#!/usr/bin/env bun
import { spawnSync } from 'node:child_process'
import { appendFileSync, mkdirSync, rmSync, unlinkSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { enableStubProviderAlone } from '../e2e/lib/fixture.mjs'
import { Instance } from '../e2e/lib/instance.mjs'
import { git } from '../e2e/lib/repository.mjs'
import { newThread, showSpace, untilActive } from '../e2e/lib/ui.mjs'
import {
  advanceOrigin,
  createCloneFixture,
  importRepository,
  startBranchThread,
} from './lib/fixture.mjs'
import {
  DAEMON,
  FsObserver,
  SHIMMED,
  buildNatives,
  heldFds,
  meterEnv,
  readShimLog,
  readTrace,
  observe,
} from './lib/probes.mjs'
import {
  categorizer,
  printScenario,
  printSummary,
  processImages,
  summarize,
} from './lib/report.mjs'

const SCENARIOS = ['cold-open', 'idle', 'switch', 'burst', 'fetch']
const flags = Object.fromEntries(
  process.argv.slice(2).map((arg) => {
    const [key, value = 'true'] = arg.replace(/^--/, '').split('=')
    return [key, value]
  }),
)
const only = flags.only ? flags.only.split(',') : SCENARIOS
for (const name of only)
  if (!SCENARIOS.includes(name)) throw new Error(`unknown scenario ${name}; known: ${SCENARIOS}`)
const IDLE_SECONDS = Number(flags.idle ?? 310)
const TAIL_SECONDS = Number(flags.tail ?? 30)
const shims = flags.shims === 'true'

class MeteredInstance extends Instance {
  env(extra = {}) {
    const env = super.env({ ...this.meterEnv, ...extra })
    if (env.METER_SHIM_DIR) env.PATH = `${env.METER_SHIM_DIR}:${env.PATH}`
    return env
  }

  daemonTags() {
    return `${super.daemonTags()} gitBundle`
  }

  daemonEnv() {
    return { ...super.daemonEnv(), DYLD_INSERT_LIBRARIES: this.meterEnv.METER_DYLIB }
  }
}

function refuseSecondDevInstance() {
  const out = spawnSync('pgrep', ['-fl', `${DAEMON}|crowbar-api`], {
    encoding: 'utf8',
  }).stdout
  const dev = out.split('\n').filter((l) => l && !l.includes('/Applications/'))
  if (dev.length)
    throw new Error(`another dev instance is running (one at a time):\n${dev.join('\n')}`)
}

async function focus(d, thread) {
  await showSpace(d, thread.spaceId)
  await untilActive(d, thread.id)
}

async function spaceAt(daemon, runDir, name) {
  const path = join(runDir, name)
  mkdirSync(path, { recursive: true })
  return (await daemon.post('/v1/spaces', { name, path })).id
}

async function burst(worktree) {
  const dir = join(worktree, 'meter-burst')
  mkdirSync(dir, { recursive: true })
  const tracked = git(worktree, 'ls-files', 'docs')
    .split('\n')
    .filter((f) => f.endsWith('.md'))
    .slice(0, 10)
  const created = []
  for (let i = 0; i < 50; i++) {
    const op = i % 5
    if (op === 2 && tracked.length)
      appendFileSync(join(worktree, tracked[i % tracked.length]), `\nmeter ${i}\n`)
    else if (op === 3 && created.length) unlinkSync(created.shift())
    else {
      const sub = op === 4 ? join(dir, `sub${i}`) : dir
      mkdirSync(sub, { recursive: true })
      const file = join(sub, `f${i}.txt`)
      writeFileSync(file, `burst ${i}\n`)
      created.push(file)
    }
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
}

const inst = new MeteredInstance()
const meterDir = join(inst.runDir, 'meter')
let exitCode = 0
let observer
try {
  refuseSecondDevInstance()
  console.log(`meter: run dir ${inst.runDir}`)
  const natives = buildNatives(meterDir)
  inst.meterEnv = meterEnv(natives, { shims })
  console.log('meter: cloning the fixture repo')
  const fx = createCloneFixture(inst.runDir)
  console.log(`meter: fixture ${fx.repoDir} (${fx.files} tracked files)`)
  mkdirSync(inst.home, { recursive: true })
  observer = new FsObserver(natives.fsevents, [inst.home, fx.projectDir, fx.sibling])
  await observer.start()
  await observer.proveSees(inst.home)

  await inst.start()
  await inst.daemon.waitHealthy()
  await enableStubProviderAlone(inst.daemon)
  const repository = await importRepository(inst.daemon, fx)
  const featureDir = await startBranchThread(inst.daemon, repository, 'meter-feature')
  const emptySpace = await spaceAt(inst.daemon, inst.runDir, 'empty')
  const landing = `#/ide/${await spaceAt(inst.daemon, inst.runDir, 'landing')}`
  await inst.launchApp(landing)
  const driver = {
    eval: (...a) => inst.driver.eval(...a),
    until: (...a) => inst.driver.until(...a),
  }
  let filled
  let empty
  const openViews = async () => {
    filled = await newThread(driver, repository.spaceId)
    empty = await newThread(driver, emptySpace)
  }
  await openViews()
  console.log(`meter: root=${fx.repoDir} feature=${featureDir}`)

  const results = []
  let daemonPid = await inst.daemonPid()
  let fds = heldFds(daemonPid)
  async function measure(name, action, tailSeconds = TAIL_SECONDS) {
    if (!only.includes(name)) return
    const from = Date.now()
    const start = fds
    await action()
    const actionSeconds = (Date.now() - from) / 1000
    const quietMs = await observe(natives.trace, tailSeconds * 1000)
    const to = Date.now()
    daemonPid = await inst.daemonPid()
    fds = heldFds(daemonPid)
    const run = {
      from,
      to,
      seconds: (to - from) / 1000,
      actionSeconds,
      quietMs,
      fds: { start, end: fds },
    }
    results.push({ name, run })
    console.log(`meter: ${name} measured (${run.seconds.toFixed(1)}s)`)
  }

  await measure('cold-open', async () => {
    fds = { total: 0, byType: {} }
    await inst.relaunchApp(landing)
    await openViews()
  })
  await measure('idle', async () => {}, IDLE_SECONDS)
  await measure('switch', async () => {
    for (let i = 0; i < 10; i++) await focus(driver, i % 2 ? filled : empty)
  })
  await measure('burst', () => burst(featureDir))
  advanceOrigin(fx, `fetch ${Date.now()}`)
  await measure('fetch', async () => git(fx.sibling, 'fetch', '--quiet', 'origin'))

  const trace = readTrace(natives.trace)
  const proc = processImages(trace, shims ? natives.shimDir : null)
  const category = categorizer({
    runDir: inst.runDir,
    home: inst.home,
    repoDir: fx.repoDir,
    base: fx.repoDir,
    feature: featureDir,
    sibling: fx.sibling,
    origin: fx.origin,
  })
  const controls = positiveControls(trace, proc, natives, daemonPid, observer)
  for (const r of results) {
    r.s = summarize(trace, proc, {
      from: r.run.from,
      to: r.run.to,
      category,
      fsevents: observer.between(r.run.from, r.run.to),
    })
    printScenario(r.name, r.s, r.run)
  }
  printSummary(results)
  const report = join(meterDir, 'report.json')
  writeFileSync(
    report,
    JSON.stringify(
      {
        fixture: { files: fx.files, shims, idleSeconds: IDLE_SECONDS, tailSeconds: TAIL_SECONDS },
        controls,
        results,
      },
      null,
      2,
    ),
  )
  console.log(`\nmeter: report ${report}`)
  if (!controls.ok) exitCode = 1
} catch (err) {
  exitCode = 1
  console.log(`meter failed: ${err.stack ?? err}`)
} finally {
  observer?.stop()
  await inst.teardown({ keep: true })
  if (flags.keep !== 'true')
    for (const dir of ['project', 'remotes', 'sibling', 'pusher'])
      rmSync(join(inst.runDir, dir), { recursive: true, force: true })
  console.log(`meter: run dir kept at ${inst.runDir}`)
}
process.exit(exitCode)

function positiveControls(trace, proc, natives, daemonPid, fsObserver) {
  const loads = trace.filter((l) => l.call === 'load')
  const daemonLoad = loads.find((l) => l.pid === daemonPid && l.path.endsWith(`/${DAEMON}`))
  const daemonOpens = trace.filter((l) => l.pid === daemonPid && l.call === 'open').length
  const children = {}
  for (const l of trace) {
    if (l.call !== 'execve' && !(l.call === 'spawn' && l.result > 0)) continue
    const c = (children[l.path] ??= { execs: 0, interposed: 0 })
    c.execs++
    if (proc.interposed.has(l)) c.interposed++
  }
  const shimLines = readShimLog(natives.shimLog)
  const shimCounts = Object.fromEntries(
    SHIMMED.map((n) => [n, shimLines.filter((l) => l.name === n).length]),
  )
  const fds = heldFds(daemonPid)
  const controls = {
    daemonPid,
    interposerInDaemon: !!daemonLoad,
    daemonOpens,
    children,
    lsofRegularFiles: fds.byType.REG ?? 0,
    fseventsCanary: fsObserver.events.some((e) => e.path.includes('.meter-canary-')),
    shims: shims ? shimCounts : 'off',
  }
  controls.ok =
    controls.interposerInDaemon &&
    daemonOpens > 0 &&
    controls.lsofRegularFiles > 0 &&
    controls.fseventsCanary &&
    (!shims || shimLines.length > 0)
  console.log('\n== positive controls')
  console.log(
    `interposer in daemon pid ${daemonPid}: ${controls.interposerInDaemon ? 'loaded' : 'NOT LOADED'}, ${daemonOpens} opens logged`,
  )
  console.log('children (exec path: execs, interposed):')
  for (const [path, c] of Object.entries(children).sort((a, b) => b[1].execs - a[1].execs))
    console.log(`  ${path}: ${c.execs}, ${c.interposed}`)
  console.log(`lsof: daemon holds ${fds.total} fds (${fds.byType.REG ?? 0} REG)`)
  console.log(`fsevents canary: ${controls.fseventsCanary ? 'seen' : 'NOT SEEN'}`)
  if (shims) console.log(`shims: ${shimLines.length} calls logged ${JSON.stringify(shimCounts)}`)
  if (!controls.ok) console.log('POSITIVE CONTROL FAILED: the counts below are not trustworthy')
  return controls
}
