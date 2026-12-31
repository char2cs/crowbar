#!/usr/bin/env bun
import { mkdirSync, rmSync } from 'node:fs'
import { join } from 'node:path'
import { REPO_ROOT } from '../lib/instance.mjs'
import { Bench } from './bench/bench.mjs'
import { flowsFor, optionsFrom } from './bench/options.mjs'
import { Computer } from './computer/computer.mjs'
import { DockerComputer, buildImage } from './computer/docker-computer.mjs'
import { FLOWS } from './flows/flows.mjs'
import { buildApp, takeApp } from './simulator/app-build.mjs'
import { findSimulator } from './simulator/simulator.mjs'

const options = optionsFrom(process.argv.slice(2))
const stamp = new Date().toISOString().replace(/[:.]/g, '-')
const artifacts = join(REPO_ROOT, 'tools/scripts/e2e/artifacts', `phone-${stamp}`)
const results = []

const makeComputer = () => (options.daemon === 'docker' ? new DockerComputer() : new Computer())

async function playOn(simulator, built) {
  const { family } = simulator
  const flows = flowsFor(FLOWS, { ...options, family })
  if (!flows.length) return
  console.log(`${simulator.name} (${simulator.udid})`)
  const bench = new Bench({
    simulator,
    built,
    folder: artifacts,
    makeComputer,
  })
  try {
    await bench.open()
    for (const flow of flows) await playOne(bench, flow)
    for (const warning of bench.warnings) console.log(`  WARNING of XCTest: ${warning}`)
  } finally {
    await bench.close()
  }
}

const lost = (error) => ({ ok: false, story: error.stack ?? String(error) })

async function playOne(bench, flow) {
  const started = Date.now()
  const { ok, story } = await bench.play(flow).catch(lost)
  results.push(ok)
  const seconds = ((Date.now() - started) / 1000).toFixed(1)
  console.log(`  ${ok ? 'PASS' : 'FAIL'} ${flow.name} (${seconds}s)`)
  if (story) console.log(story.replace(/^/gm, '    '))
}

async function simulators() {
  const { udid, families } = options
  if (udid) return [await findSimulator({ udid })]
  return Promise.all(families.map((family) => findSimulator({ family })))
}

for (const family of options.families) flowsFor(FLOWS, { ...options, family })
mkdirSync(artifacts, { recursive: true })
const chosen = await simulators()
if (options.daemon === 'docker') await buildImage()
const built = options.built ? takeApp(options.built) : await buildApp()
for (const simulator of chosen)
  await playOn(simulator, built).catch((error) => {
    results.push(false)
    console.log(`  FAIL ${simulator.name}: ${error.stack ?? error}`)
  })

const passed = results.filter(Boolean).length
const isGood = passed === results.length && results.length > 0
console.log(`e2e-phone: ${passed}/${results.length} flows passed; kept: ${artifacts}`)
if (isGood && !options.keeps) rmSync(artifacts, { recursive: true, force: true })
process.exit(isGood ? 0 : 1)
