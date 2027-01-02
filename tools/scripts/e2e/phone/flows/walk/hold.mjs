import { FOLDERS, REPOSITORY, THREADS } from '../../computer/household.mjs'
import { fits } from '../../driver/fits.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { KEYBOARD, row, says } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { answer } from '../../moves/alert.mjs'
import { carry, carryOutOfTheMenu, slideInTheMenu } from '../../moves/carry.mjs'
import { start } from '../../moves/connect.mjs'
import { isAboveTheCard } from '../../moves/card.mjs'
import { LIST_BACK, bring, openFolder } from '../../moves/walk.mjs'

const [PLANS] = FOLDERS
const NEW_NAME = `${THREADS.resting} green`
const REFUSED = says('A row stays in the project home or the repo it belongs to')

export default {
  name: 'hold',
  async run(scene) {
    await start(scene)
    const { title, entry } = await renameFromTheMenu(scene)
    await chooseWithoutLifting(scene, title, entry)
    await carryInto(scene, title)
    await carryOut(scene, title)
    await letGoOutside(scene, title)
    await carryWhereItIsRefused(scene)
  },
}

async function renameFromTheMenu({ phone, agent, household }) {
  phone.step('hold a row and rename it from the menu')
  await phone.hold(row(THREADS.resting))
  for (const entry of ['New folder', 'New thread', 'Move to…', 'Rename']) await phone.see(entry)
  const entry = middleOf(await phone.read('Rename'))
  await phone.tap('Rename')
  await phone.see(KEYBOARD)
  await phone.type(NEW_NAME)
  await answer(phone, 'Rename', 'Rename')
  await phone.see(row(NEW_NAME))
  assertEqual((await agent.thread(household.threads.resting)).title, NEW_NAME, 'the new name')
  return { title: NEW_NAME, entry }
}

async function chooseWithoutLifting({ phone, agent, household }, title, entry) {
  phone.step('with the menu open, move straight down and let go on an entry')
  const before = await phone.read(row(title))
  await slideInTheMenu(phone, row(title), entry)
  await answer(phone, 'Rename', 'Cancel')
  assertEqual((await phone.read(row(title))).area, before.area, 'the row stands where it stood')
  assertEqual(await agent.placeOf(household.threads.resting), '', 'nothing was carried')
}

async function carryInto({ phone, agent, household }, title) {
  phone.step('carry the row into a folder before its menu is open')
  await carry(phone, row(title), middleOf(await phone.read(row(PLANS))))
  await agent.staysIn(household.threads.resting, household.folders[PLANS])
  await phone.seeGone(row(title))
  await openFolder(phone, PLANS)
  await phone.see(row(title))
}

async function carryOut({ phone, agent, household }, title) {
  phone.step('move sideways out of the open menu and carry it over the back button')
  await carryOutOfTheMenu(phone, row(title), middleOf(await phone.read(LIST_BACK)))
  await agent.staysIn(household.threads.resting, '')
  await phone.seeGone(row(title))
  await phone.tap(LIST_BACK)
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
  const screen = await phone.list()
  const isShown = ([, title]) =>
    screen.parts.some((part) => fits(row(title), part) && isAboveTheCard(screen, part))
  const lowest = Object.entries(THREADS).findLast(isShown)
  assert(lowest, 'a thread and the repository are on the screen together')
  return lowest
}
