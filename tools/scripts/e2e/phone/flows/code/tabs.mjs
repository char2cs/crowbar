import { BRANCHES } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { id } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { openCode } from '../../moves/code.mjs'
import { everyTab, tabsOn } from '../../moves/tabs.mjs'
import { carryOutOfTheMenu } from '../../moves/carry.mjs'
import { openBranch } from '../../moves/walk.mjs'

const [LAMP] = BRANCHES
const FILE = 'README.md'
const FOLDER = 'src'
const REVIEW = 'Review'
const TERMINALS = 5
const NEW_FILES = 3
const COUNT = 10

export default {
  name: 'tabs',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openBranch(phone, LAMP)
    await openCode(phone)
    await openTen(phone)
    const before = await everyTab(phone)
    assertEqual(before.length, COUNT, 'ten tabs are open')
    for (const name of [FILE, REVIEW]) assert(labelsOf(before).includes(name), `${name} is a tab`)
    await closeOneInTheMiddle(phone, before)
    await moveAFile(phone)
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

async function moveAFile(phone) {
  phone.step(`hold “${FILE}” and carry it out of its menu into “${FOLDER}”`)
  const [file, folder] = [FILE, FOLDER].map((path) => id(`file ${path}`))
  await phone.tap(id('open-files-code'))
  await phone.see(file)
  await phone.hold(file)
  const [share, remove] = [await phone.read('Share…'), await phone.read('Delete')]
  assert(share.area.y < remove.area.y, 'deleting stands below everything else')
  await phone.tap('Copy Path')
  await phone.seeGone('Delete')
  await carryOutOfTheMenu(phone, file, middleOf(await phone.read(folder)))
  await phone.seeGone(file)
  await phone.tap(folder)
  await phone.see(id(`file ${FOLDER}/${FILE}`))
}

async function openAnother(phone, what) {
  await phone.tap(id('New tab'))
  await phone.see(id(`open ${what}`))
  await phone.tap(id(`open ${what}`))
  await phone.seeGone(id(`open ${what}`))
}

const labelsOf = (tabs) => tabs.map((tab) => tab.label)
const idsOf = (tabs) => tabs.map((tab) => tab.id)

async function closeOneInTheMiddle(phone, before) {
  const [, middle] = await tabsOn(phone)
  phone.step(`close “${middle.label}”`)
  await phone.tap(id(middle.id))
  await phone.see({ id: middle.id, state: 'selected' })
  await phone.tap(id(middle.id.replace('tab', 'close')))
  await phone.seeGone(id(middle.id))
  await phone.see({ idStart: 'tab ', state: 'selected' })
  const left = idsOf(before).filter((one) => one !== middle.id)
  assertEqual(idsOf(await everyTab(phone)), left, 'the other tabs stand in their order')
}
