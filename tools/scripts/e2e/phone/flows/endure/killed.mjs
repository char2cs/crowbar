import { join } from 'node:path'
import { BRANCHES } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { KEYBOARD, button, id } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { openCode, openFile } from '../../moves/code.mjs'
import { start } from '../../moves/connect.mjs'
import { openBranch } from '../../moves/walk.mjs'

const [LAMP] = BRANCHES
const FOLDER = 'src'
const FILE = 'lamp.txt'
const KEPT = 'bright\n'
const IN_THE_FILE = 'and warm'
const IN_THE_NEW_ONE = 'oil for the lamp'
const UNSAVED = ', not saved'

export default {
  name: 'killed',
  async run(scene) {
    const { phone, household } = scene
    await start(scene)
    await openBranch(phone, LAMP)
    await openCode(phone)
    await openFile(phone, FOLDER, FILE)
    const named = await writeInto(phone, IN_THE_FILE)
    await phone.tap(id('New tab'))
    await phone.tap(id('open new-file'))
    await phone.seeGone(id('open new-file'))
    const unnamed = await writeInto(phone, IN_THE_NEW_ONE)
    phone.step('the app is killed while it is in front')
    await phone.terminate()
    await phone.launch()
    await phone.see(id('title-code'))
    await phone.see({ ...unnamed, state: 'selected' })
    await phone.see(named)
    const { path: folder } = await household.folderFor(LAMP)
    await saveTheNamed(scene, named, join(folder, FOLDER, FILE))
    await saveTheUnnamed(scene, unnamed, folder)
  },
}

async function writeInto(phone, text) {
  phone.step(`write “${text}” and do not save it`)
  const { y } = middleOf(await phone.list())
  const { x } = middleOf(await phone.read(id('title-code')))
  await phone.move([{ speed: 1, points: [{ x, y }] }])
  await phone.see(KEYBOARD)
  await phone.type(text)
  const written = { idStart: 'tab ', state: 'selected', says: UNSAVED }
  await phone.see(written)
  const { id: tab, label } = await phone.read(written)
  return { id: tab, label }
}

async function saveTheNamed({ phone, computer }, named, path) {
  phone.step('the text of the named file is back')
  await saveAndClose(phone, named)
  await phone.seeGone(id(named.id))
  const saved = await computer.machine.read(path)
  assertEqual(saved.split(IN_THE_FILE).join(''), KEPT, 'nothing else changed')
  assertEqual(saved.length, KEPT.length + IN_THE_FILE.length, 'the text was written once')
}

async function saveTheUnnamed({ phone, computer }, unnamed, folder) {
  phone.step('the text of the file without a name is back')
  await saveAndClose(phone, unnamed)
  await phone.see('Save as')
  await phone.tap(button('Save'))
  await phone.seeGone(id(unnamed.id))
  await phone.seeGone('Save as')
  const [name] = unnamed.label.split(UNSAVED)
  assertEqual(await computer.machine.read(join(folder, name)), IN_THE_NEW_ONE, 'the new file')
}

async function saveAndClose(phone, tab) {
  await phone.tap(id(tab.id))
  await phone.see({ ...tab, state: 'selected' })
  await phone.tap(id(tab.id.replace('tab', 'close')))
  await phone.see('Unsaved Changes')
  await phone.tap(button('Save'))
}
