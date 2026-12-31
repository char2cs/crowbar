import { FOLDERS, THREADS } from '../../computer/household.mjs'
import { button, id, row } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { isWhole, pagesBeside } from '../../moves/pages.mjs'
import { FIELD, searchFor } from '../../moves/search.mjs'
import { inFolder, inThread, openFolder, openHosts, openThread } from '../../moves/walk.mjs'

const WAYS = ['left', 'upsideDown', 'right', 'upright']
const [PLANS, SUMMER, JULY] = FOLDERS
const SOUGHT = 'swallows'

export default {
  name: 'turning',
  family: 'iPad',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await turnAround(phone, 'the list', { threads: row(THREADS.resting) })
    await openFolder(phone, PLANS)
    await turnAround(phone, 'a folder', { threads: inFolder(PLANS) })
    await searchFor(phone, SOUGHT)
    await turnAround(phone, 'a search', {
      threads: { ...FIELD, value: SOUGHT },
    })
    await phone.tap(button('Clear'))
    await phone.tap(button('Cancel'))
    await phone.seeGone(FIELD)
    await openAThreadBesideTheList(phone)
  },
}

async function openAThreadBesideTheList(phone) {
  await openFolder(phone, SUMMER)
  await openFolder(phone, JULY)
  await openThread(phone, THREADS.deep)
  const beside = { threads: inFolder(JULY), thread: inThread(THREADS.deep) }
  await turnAround(phone, 'a thread', beside)
  await openHosts(phone)
  await turnAround(phone, 'the hosts', { hosts: id('rail-settings') })
  await phone.tap(id('shut-strip'))
  await phone.seeGone(id('shut-strip'))
  await turnAround(phone, 'the thread again', beside)
}

async function turnAround(phone, what, marks) {
  for (const way of WAYS) {
    phone.step(`${what}, turned ${way}`)
    await phone.turn(way)
    await standsWhole(phone, what, marks)
  }
}

async function standsWhole(phone, what, marks) {
  const opened = Object.keys(marks).at(-1)
  const screen = await phone.list()
  const names = opened === 'hosts' ? ['hosts'] : pagesBeside(opened, screen.area.width)
  for (const name of names) {
    await phone.see(marks[name])
    const part = await phone.read(marks[name])
    const said = `“${part.label}” is on the ${screen.area.width} wide screen`
    assert(isWhole(part, screen), `${what}: ${said}`)
  }
}
