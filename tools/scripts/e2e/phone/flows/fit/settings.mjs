import { SPACES } from '../../computer/household.mjs'
import { id, says } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { openHosts } from '../../moves/walk.mjs'

const LEVEL = id('row:defaultPermissionLevel/value')
const SECOND_COLOUR = id('dot-1')
const PAGES = {
  theme: 'Theme',
  providers: 'Agents',
  extensions: 'Extensions',
  terminal: 'Terminal',
  appearance: 'Fonts & display',
  general: 'General',
  editor: 'Editor',
}

export default {
  name: 'settings',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openHosts(phone)
    await phone.tap(id('rail-settings'))
    await phone.see(id('root:mode/open'))
    await listsItsPages(phone)
    await chooseTheMode(phone)
    await shareTheLevel(scene)
    await phone.tap(id('close'))
    await phone.seeGone(id('close'))
    await changeTheTheme(phone)
  },
}

async function listsItsPages(phone) {
  for (const [page, name] of Object.entries(PAGES)) {
    await phone.see(id(`root:${page}`))
    await phone.see(says(name))
  }
}

async function chooseTheMode(phone) {
  for (const mode of ['Dark', 'Light', 'System']) {
    phone.step(`choose ${mode}`)
    await phone.tap({ label: mode, role: 'button' })
    await phone.see({ label: mode, role: 'button', state: 'selected' })
  }
}

async function shareTheLevel({ phone, computer }) {
  phone.step('change what the computer keeps')
  const level = async () => (await computer.daemon.get('/v1/providers/permission-level')).level
  assertEqual(await level(), 'full-auto', 'the level the computer begins with')
  await phone.tap(id('root:providers'))
  await phone.see(LEVEL)
  await phone.tap(LEVEL)
  await phone.see('Guarded')
  await phone.tap('Guarded')
  await phone.see({ ...LEVEL, value: 'Guarded' })
  assertEqual(await level(), 'guarded', 'the computer keeps the level that was chosen')
}

async function changeTheTheme(phone) {
  phone.step(`change the theme of ${SPACES[0]}`)
  await openTheme(phone)
  const { value: before } = await phone.read(id('strength'))
  assert(before, 'the strength says how much it is')
  if (await phone.has(SECOND_COLOUR)) await phone.tap(id('removeDot'))
  await phone.seeGone(SECOND_COLOUR)
  await phone.tap(id('addDot'))
  await phone.see(SECOND_COLOUR)
  await phone.tap(id('close'))
  await phone.seeGone(id('close'))
  await openTheme(phone)
  await phone.see(SECOND_COLOUR)
  await phone.see(says('Colour strength'))
}

async function openTheme(phone) {
  if (!(await phone.has(id('rail-theme')))) await openHosts(phone)
  await phone.tap(id('rail-theme'))
  await phone.see(id('strength'))
}
