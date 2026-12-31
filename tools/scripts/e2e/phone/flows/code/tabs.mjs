import { BRANCHES } from '../../computer/household.mjs'
import { id } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { openCode } from '../../moves/code.mjs'
import { openThread, openThreadsIn } from '../../moves/walk.mjs'

const [LAMP] = BRANCHES
const FILE = 'README.md'
const REVIEW = 'Branch review'
const TERMINALS = 5
const NEW_FILES = 3
const COUNT = 10
const NEW_TAB = 'tab new'

export default {
  name: 'tabs',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openThreadsIn(phone, LAMP)
    await openThread(phone, `Mend the ${LAMP}`)
    await openCode(phone)
    await openTen(phone)
    const before = await tabsOn(phone)
    assertEqual(before.length, COUNT, 'ten tabs are open')
    for (const name of [FILE, REVIEW]) assert(labelsOf(before).includes(name), `${name} is a tab`)
    await closeOneInTheMiddle(phone, before)
  },
}

async function openTen(phone) {
  await phone.tap(id('open-files-code'))
  await phone.see(id(`file ${FILE}`))
  await phone.tap(id(`file ${FILE}`))
  await phone.see({ idStart: 'tab ', label: FILE, state: 'selected' })
  await openAnother(phone, 'git.review')
  await phone.see({ idStart: 'tab ', label: REVIEW, state: 'selected' })
  for (let made = 0; made < TERMINALS; made += 1) await openAnother(phone, 'terminal')
  for (let made = 0; made < NEW_FILES; made += 1) await openAnother(phone, 'new-file')
}

async function openAnother(phone, what) {
  await phone.tap(id('New tab'))
  await phone.see(id(`open ${what}`))
  await phone.tap(id(`open ${what}`))
  await phone.seeGone(id(`open ${what}`))
}

async function tabsOn(phone) {
  const { parts } = await phone.list()
  return parts.filter((part) => part.id.startsWith('tab ') && part.id !== NEW_TAB)
}

const labelsOf = (tabs) => tabs.map((tab) => tab.label)
const idsOf = (tabs) => tabs.map((tab) => tab.id)

async function closeOneInTheMiddle(phone, before) {
  const { area } = await phone.list()
  const isWhole = (tab) => tab.area.x >= area.x && tab.area.x + tab.area.width <= area.width
  const middle = before.slice(1, -1).find(isWhole)
  phone.step(`close “${middle.label}”`)
  await phone.tap(id(middle.id))
  await phone.see({ id: middle.id, state: 'selected' })
  await phone.tap(id(middle.id.replace('tab', 'close')))
  await phone.seeGone(id(middle.id))
  const left = idsOf(before).filter((one) => one !== middle.id)
  assertEqual(idsOf(await tabsOn(phone)), left, 'the other tabs stand in their order')
  await phone.see({ idStart: 'tab ', state: 'selected' })
}
