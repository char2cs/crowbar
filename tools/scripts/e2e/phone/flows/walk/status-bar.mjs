import { ANSWER, SPACES, THREADS } from '../../computer/household.mjs'
import { fits } from '../../driver/fits.mjs'
import { id, row, words } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { chosenSpace, start } from '../../moves/connect.mjs'
import { openThread } from '../../moves/walk.mjs'

const [STUDIO, GARDEN] = SPACES
const COUNT = 45
const LINES = 120
const NEXT_QUESTION = 'What is every boat called?'
const LAST = 'Every boat has its name.'
const PULLS = 2
const ACROSS = 0.2
const FROM_THE_TOP = 20
const A_TAP = 0.06

export default {
  name: 'status-bar',
  family: 'iPhone',
  async run(scene) {
    const { phone, household } = scene
    await household.crowd(COUNT)
    await start(scene, GARDEN)
    await phone.see({ idStart: 'row ' })
    const { parts } = await phone.list()
    const first = parts.find((part) => part.id.startsWith('row ')).label
    for (let pull = 0; pull < PULLS; pull += 1) await phone.pull('up')
    await leadsBackTo(phone, row(first))
    await phone.tap(id(`space ${household.spaces[STUDIO]}`))
    await phone.see(chosenSpace(household.spaces[STUDIO]))
    await openThread(phone, THREADS.finished)
    await phone.see(words(ANSWER))
    await writeALot(scene)
    await leadsBackTo(phone, words(ANSWER))
  },
}

async function writeALot({ phone, agent, household }) {
  const { finished } = household.threads
  const boats = Array.from({ length: LINES }, (_, at) => `Boat ${at + 1} is moored.`)
  await agent.hear(finished, NEXT_QUESTION)
  await agent.finish(finished, [...boats, LAST].join('\n\n'))
  await phone.reads(LAST)
}

async function leadsBackTo(phone, target) {
  phone.step('tap the status bar')
  assert(!(await isSeen(phone, target)), 'what stands at the top was scrolled away')
  await tapTheStatusBar(phone)
  assert(await isSeen(phone, target), 'the page in front came to its top')
}

async function isSeen(phone, target) {
  const { area, parts } = await phone.list()
  const isInside = (part) => part.area.y >= area.y && part.area.y < area.y + area.height
  return parts.some((part) => fits(target, part) && isInside(part))
}

async function tapTheStatusBar(phone) {
  const { area } = await phone.list()
  const point = { x: area.x + area.width * ACROSS, y: area.y + FROM_THE_TOP, lies: A_TAP }
  await phone.move([{ speed: 1, points: [point] }])
}
