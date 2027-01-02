import { SPACES } from '../../computer/household.mjs'
import { fits } from '../../driver/fits.mjs'
import { id, says } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { openHosts } from '../../moves/walk.mjs'

const LEVEL = id('row:defaultPermissionLevel/value')
const AGENTS = id('root:providers')
const BACK_OF_IOS = id('BackButton')
const OF_THE_DESKTOP = id('root:general')
const FIRST_COLOUR = id('dot-0')
const SECOND_COLOUR = id('dot-1')
const PAGES = {
  terminal: 'Terminal',
  appearance: 'Fonts & display',
  editor: 'Editor',
  'file-explorer': 'Files',
  providers: 'Agents',
  devices: 'Devices',
  'active-sessions': 'Active sessions',
  extensions: 'All extensions',
}
const FINGER = 44
const GROUPS = ['Client', 'Engine', 'Extensions']
const MOVED = [id('root:host'), id('root:mode'), id('root:theme')]

export default {
  name: 'settings',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openHosts(phone)
    await phone.tap(id('rail-settings'))
    await phone.see(id('root:terminal'))
    await closesUnderAFinger(phone)
    await listsItsPages(phone)
    await shareTheLevel(scene)
    await returnToTheRoot(phone)
    await phone.tap(id('close'))
    await phone.seeGone(id('close'))
    await changeTheTheme(phone)
  },
}

async function listsItsPages(phone) {
  phone.step('the settings list their pages')
  for (const moved of MOVED)
    assert(!(await phone.has(moved)), 'the strip has the hosts and the look')
  for (const [page, name] of Object.entries(PAGES)) {
    await scrollTo(phone, id(`root:${page}`), 'up')
    await phone.see(says(name))
  }
  for (const group of GROUPS.toReversed()) await scrollTo(phone, { label: group }, 'down')
  assert(!(await phone.has(OF_THE_DESKTOP)), 'the settings of a window stay on the desktop')
}

async function scrollTo(phone, target, way) {
  const { area, parts } = await phone.list()
  const isWhole = ({ y, height }) => y >= area.y && y + height <= area.y + area.height
  const isShown = parts.some((part) => fits(target, part) && isWhole(part.area))
  if (!isShown) await phone.pull(way)
  await phone.see(target)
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
  await scrollTo(phone, AGENTS, 'down')
  await phone.tap(AGENTS)
  await phone.see(LEVEL)
  await phone.tap(LEVEL)
  await phone.see('Guarded')
  await phone.tap('Guarded')
  await phone.see({ ...LEVEL, value: 'Guarded' })
  assertEqual(await level(), 'guarded', 'the computer keeps the level that was chosen')
}

async function returnToTheRoot(phone) {
  phone.step('back to the first page of the settings')
  await phone.tap(BACK_OF_IOS)
  await phone.seeGone(LEVEL)
  await phone.see(AGENTS)
}

async function changeTheTheme(phone) {
  phone.step(`change the theme of ${SPACES[0]}`)
  await openTheme(phone)
  await closesUnderAFinger(phone)
  await chooseTheMode(phone)
  const { value: before } = await phone.read(id('strength'))
  assert(before, 'the strength says how much it is')
  assert(!(await phone.has(FIRST_COLOUR)), 'the space begins without a colour')
  for (const colour of [FIRST_COLOUR, SECOND_COLOUR]) {
    await phone.tap(id('addDot'))
    await phone.see(colour)
  }
  await phone.tap(id('removeDot'))
  await phone.seeGone(SECOND_COLOUR)
  await phone.tap(id('addDot'))
  await phone.see(SECOND_COLOUR)
  await phone.tap(id('close'))
  await phone.seeGone(id('close'))
  await openTheme(phone)
  await phone.see(SECOND_COLOUR)
  await phone.see(says('Colour strength'))
}

async function closesUnderAFinger(phone) {
  const { area } = await phone.read(id('close'))
  const isRoomy = Math.min(area.width, area.height) >= FINGER
  assert(isRoomy, `a finger needs ${FINGER} x ${FINGER}, Close has ${area.width} x ${area.height}`)
}

async function openTheme(phone) {
  if (!(await phone.has(id('rail-theme')))) await openHosts(phone)
  await phone.tap(id('rail-theme'))
  await phone.see(id('strength'))
}
