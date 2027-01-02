import { Agent } from '../../computer/agent.mjs'
import { Household, THREADS } from '../../computer/household.mjs'
import { button, id, row, title } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { chosenSpace, comeToTheCode, start } from '../../moves/connect.mjs'
import { answer } from '../../moves/alert.mjs'
import { openHosts } from '../../moves/walk.mjs'

const ATTIC = 'Attic'
const DUSTY = 'Dust the beams'
const ADD = id('rail-add-host')
const CANCEL = { id: 'back', label: 'Cancel' }
const BACK = { id: 'back', label: 'Back' }
const HOST = 'host-'
const CHOOSER = id('root:engine/host')
const RENAME = 'Rename…'
const REVOKE = 'Revoke'
const ADDED = ' up'
const ASKED = { role: 'alert', says: REVOKE }

export default {
  name: 'second-computer',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    const attic = await furnish(scene)
    await start(scene)
    await openHosts(phone)
    const [first] = await hostsOn(phone)
    await cancelAtEachStep(scene, attic)
    await connectTheSecond(scene, attic)
    await landsInItsPlace(phone, first, attic)
    await choosesWhoseEngine(phone, first, attic)
    await renamesAndKeeps(phone, attic)
    await returnToTheFirst(scene, first)
  },
}

async function furnish({ makeComputer }) {
  const computer = makeComputer()
  await computer.start()
  const agent = new Agent(computer)
  const spaceId = await new Household(computer, agent).space(ATTIC)
  await agent.rest({ spaceId }, DUSTY)
  return { computer, spaceId, told: await computer.code() }
}

async function hostsOn(phone) {
  const { parts } = await phone.list()
  return parts.filter((part) => part.id.startsWith(HOST)).toSorted((a, b) => a.area.y - b.area.y)
}

async function cancelAtEachStep({ phone }, { computer, told }) {
  phone.step('cancel at the page for typing')
  await phone.tap(ADD)
  await phone.answerAlert('Don’t Allow')
  await phone.see(title('What’s its address?'))
  await stepBack(phone, 'The camera is off')
  await cancel(phone)
  phone.step('cancel at the code')
  await phone.tap(ADD)
  await comeToTheCode(phone, { computer, ...told })
  await stepBack(phone, 'Is this the one?')
  await stepBack(phone, 'What’s its address?')
  await stepBack(phone, 'The camera is off')
  await cancel(phone)
  assertEqual((await computer.devices()).length, 0, 'the second computer knows no phone yet')
}

async function stepBack(phone, heading) {
  await phone.tap(BACK)
  await phone.see({ label: heading })
}

async function cancel(phone) {
  await phone.tap(CANCEL)
  await phone.seeGone(CANCEL)
  await phone.see(ADD)
  assertEqual((await hostsOn(phone)).length, 1, 'the strip is as it was')
}

async function connectTheSecond({ phone }, { computer, told, spaceId }) {
  phone.step('connect the second computer')
  await phone.tap(ADD)
  await comeToTheCode(phone, { computer, ...told })
  await phone.type(told.code)
  await phone.see(title(`${told.name} is connected`))
  await phone.tap(button(`Open ${ATTIC}`))
  await phone.see(chosenSpace(spaceId))
  await phone.see(row(DUSTY))
}

async function landsInItsPlace(phone, first, { told }) {
  if (!(await phone.has(ADD))) await openHosts(phone)
  const hosts = await hostsOn(phone)
  assertEqual(hosts.length, 2, 'the strip has both computers')
  assertEqual(hosts[0].id, first.id, 'the first one kept its place')
  assertEqual(hosts[1].label, told.name, 'the second one stands under it')
}

async function choosesWhoseEngine(phone, first, { told }) {
  phone.step('the settings show the engine of the computer that is chosen')
  await phone.tap(id('rail-settings'))
  await phone.see({ ...CHOOSER, value: told.name })
  await phone.tap(CHOOSER)
  await phone.tap(button(first.label))
  await phone.see({ ...CHOOSER, value: first.label })
  await phone.tap(id('close'))
  await phone.seeGone(id('close'))
}

async function renamesAndKeeps(phone, { told }) {
  phone.step('hold a computer in the strip, rename it and keep it')
  const [, second] = await hostsOn(phone)
  await phone.hold(id(second.id))
  await phone.see(REVOKE)
  await phone.tap(RENAME)
  await phone.type(ADDED)
  await answer(phone, `Rename ${told.name}`, 'Rename')
  await phone.see({ ...id(second.id), label: `${told.name}${ADDED}`, state: 'selected' })
  await phone.hold(id(second.id))
  await phone.tap(REVOKE)
  await phone.see(ASKED)
  await phone.tap(button('Cancel'))
  await phone.seeGone(ASKED)
  assertEqual((await hostsOn(phone)).length, 2, 'the computer stays until it is revoked')
}

async function returnToTheFirst({ phone }, first) {
  phone.step('return to the first computer')
  await phone.tap(id(first.id))
  await phone.see(row(THREADS.resting))
  await phone.seeGone(row(DUSTY))
}
