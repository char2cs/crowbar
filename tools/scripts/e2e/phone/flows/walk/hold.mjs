import { FOLDERS, REPOSITORY, THREADS } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { KEYBOARD, button, row, says } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { carry, topOf } from '../../moves/carry.mjs'
import { start } from '../../moves/connect.mjs'
import { LIST_BACK, bring, openFolder } from '../../moves/walk.mjs'

const [PLANS] = FOLDERS
const ADDED = ' green'
const TO_OPEN = 1.2
const REFUSED = says('A row stays in the project home or the repo it belongs to')

export default {
  name: 'hold',
  family: 'iPhone',
  async run(scene) {
    await start(scene)
    const title = await renameFromTheMenu(scene)
    await carryInto(scene, title)
    await carryOut(scene, title)
    await letGoOutside(scene, title)
    await carryWhereItIsRefused(scene)
  },
}

async function renameFromTheMenu({ phone, agent, household }) {
  phone.step('hold a row and rename it from the menu')
  const title = `${THREADS.resting}${ADDED}`
  await phone.hold(row(THREADS.resting))
  for (const entry of ['New folder', 'New thread', 'Move to…', 'Rename']) await phone.see(entry)
  await phone.tap('Rename')
  await phone.see(KEYBOARD)
  await phone.type(ADDED)
  await phone.tap(button('Rename'))
  await phone.see(row(title))
  assertEqual((await agent.thread(household.threads.resting)).title, title, 'the new name')
  return title
}

async function carryInto({ phone, agent, household }, title) {
  phone.step('carry the row into a folder')
  await carry(phone, row(title), middleOf(await phone.read(row(PLANS))))
  await agent.staysIn(household.threads.resting, household.folders[PLANS])
  await phone.seeGone(row(title))
  await openFolder(phone, PLANS)
  await phone.see(row(title))
}

async function carryOut({ phone, agent, household }, title) {
  phone.step('carry it out over the back button')
  await phone.tap(LIST_BACK)
  await phone.see(row(THREADS.finished))
  const place = topOf(await phone.read(row(THREADS.finished)))
  await openFolder(phone, PLANS)
  const back = middleOf(await phone.read(LIST_BACK))
  await carry(phone, row(title), { ...back, rests: TO_OPEN }, place)
  await agent.staysIn(household.threads.resting, '')
  await phone.see(row(title))
  await phone.see(row(PLANS))
}

async function letGoOutside({ phone, agent, household }, title) {
  phone.step('let it go outside of the list')
  const before = await phone.read(row(title))
  const { area } = await phone.list()
  const outside = middleOf(await phone.read({ idStart: 'space ', state: 'selected' }))
  await carry(phone, row(title), { x: area.width / 2, y: outside.y })
  assertEqual((await phone.read(row(title))).area, before.area, 'the row stands where it stood')
  assertEqual(await agent.placeOf(household.threads.resting), '', 'the thread stayed in the space')
}

async function carryWhereItIsRefused({ phone, agent, household }) {
  phone.step('carry a row into a repository')
  const repository = row(REPOSITORY)
  await bring(phone, repository)
  const [name, title] = await lowestThread(phone)
  await carry(phone, row(title), middleOf(await phone.read(repository)))
  await phone.see(REFUSED)
  assertEqual(await agent.placeOf(household.threads[name]), '', `“${title}” stayed in the space`)
}

async function lowestThread(phone) {
  const { parts } = await phone.list()
  const isShown = ([, title]) =>
    parts.some((part) => part.id.startsWith('row ') && part.label === title)
  const lowest = Object.entries(THREADS).findLast(isShown)
  assert(lowest, 'a thread and the repository are on the screen together')
  return lowest
}
