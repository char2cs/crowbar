import { availableParallelism, loadavg } from 'node:os'
import { SPACES } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { found, id, row } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { usualOf } from '../../film/opening.mjs'
import { start } from '../../moves/connect.mjs'
import { searchFor } from '../../moves/search.mjs'
import { THREAD_BACK, inThread } from '../../moves/walk.mjs'
import { memoryOf, processorOf } from '../../simulator/load.mjs'

const COUNT = 1000
const [, GARDEN] = SPACES
const MOST_MEGABYTES = 120
const MOST_SECONDS = 1
const MOST_PERCENT = 1
const OPENINGS = 5
const FLINGS = 6
const WAY_BACK = 4 * FLINGS
const SOUGHT = 'Seedling 777'

export default {
  name: 'crowd',
  family: 'iPhone',
  minutes: 15,
  async run(scene) {
    const { phone, household } = scene
    await household.crowd(COUNT)
    await start(scene, GARDEN)
    await openAgain(scene)
    await staysWithin(scene, 'after opening')
    await flingThrough(phone)
    await staysWithin(scene, 'after the whole list')
    await searchFor(phone, SOUGHT)
    await phone.see(found(SOUGHT))
    await phone.tap(found(SOUGHT))
    await phone.see(inThread(SOUGHT))
    await phone.tap(THREAD_BACK)
    await phone.see({ idStart: 'row ' })
    await phone.slide('right', { from: 'edge' })
    await phone.see(id('rail-settings'))
  },
}

async function openAgain(scene) {
  scene.phone.step('film how long the app takes to its first picture')
  const taken = []
  for (let run = 1; run <= OPENINGS; run += 1) taken.push(await openingOf(scene, run))
  const told = taken.map((seconds) => seconds.toFixed(2)).join(', ')
  const usual = usualOf(taken)
  const load = `the Mac’s load is ${loadavg()[0].toFixed(1)} on ${availableParallelism()} cores`
  assert(usual <= MOST_SECONDS, `the first picture took ${usual.toFixed(2)} s (${told}); ${load}`)
}

async function openingOf({ phone, film }, run) {
  const { area } = await phone.list()
  const middle = middleOf(await phone.read({ idStart: 'space ', state: 'selected' })).y
  await phone.terminate()
  const filmed = film(`first-picture-${run}`)
  await filmed.start()
  await openToTheList(phone).finally(() => filmed.stop())
  return filmed.opening({ middle, points: area.width })
}

async function openToTheList(phone) {
  await phone.launch()
  await phone.see({ idStart: 'row ' })
}

async function staysWithin({ phone, simulator }, when) {
  const pid = await simulator.pid()
  const megabytes = await memoryOf(pid)
  phone.step(`${when} the app holds ${megabytes.toFixed(1)} MB`)
  assert(megabytes < MOST_MEGABYTES, `${when} the app holds ${megabytes.toFixed(1)} MB`)
  const percent = await processorOf(pid)
  assert(percent < MOST_PERCENT, `${when} the app at rest takes ${percent}% of the processor`)
}

async function flingThrough(phone) {
  const first = await topRow(phone)
  for (let fling = 0; fling < FLINGS; fling += 1) await phone.pull('up')
  const later = await topRow(phone)
  assert(first !== later, `the list moved on from “${first}”`)
  await phone.see(row(later))
  for (let fling = 0; fling < WAY_BACK && !(await phone.has(row(first))); fling += 1)
    await phone.pull('down')
  await phone.see(row(first))
}

async function topRow(phone) {
  const { parts } = await phone.list()
  return parts.find((part) => part.id.startsWith('row ')).label
}
