import { freePort } from '../../../lib/instance.mjs'
import { SPACES, THREADS } from '../../computer/household.mjs'
import { button, id, note, row } from '../../driver/target.mjs'
import { WELCOME, connectByLink, nameIn, openSpace } from '../../moves/connect.mjs'

const NEWS = ['Feed the cat', 'Close the windows', 'Water the lawn']
const TRY_AGAIN = id('press retry-host')
const PAIR_AGAIN = id('press pair-again')

export default {
  name: 'computer-away',
  family: 'iPhone',
  async run(scene) {
    const { phone, computer } = scene
    const next = freePort()
    const link = await computer.link([computer.detour.port, next])
    await phone.launch()
    await phone.see(WELCOME)
    await connectByLink(scene, link)
    await openSpace(scene, SPACES[0])
    await fallAsleep(scene, nameIn(link))
    phone.step('the computer wakes at the same address')
    await computer.wake()
    await isBack(scene, NEWS[0])
    await fallAsleep(scene, nameIn(link))
    phone.step('the computer wakes at another address of its code')
    await computer.wake(next)
    await isBack(scene, NEWS[1])
    await loseTheKey(scene, nameIn(link))
  },
}

async function fallAsleep({ phone, computer }, name) {
  phone.step('the computer falls asleep')
  await computer.sleep()
  await phone.see({ id: 'notice', label: `Reconnecting to ${name}` })
  await phone.see(note(`${name} can't be reached.`))
  await phone.see(TRY_AGAIN)
  await phone.see(row(THREADS.resting))
}

async function isBack({ phone, agent, household }, title) {
  await phone.seeGone(id('notice'))
  await phone.seeGone(TRY_AGAIN)
  await agent.rest({ spaceId: household.spaces[SPACES[0]] }, title)
  await phone.see(row(title))
}

async function loseTheKey(scene, name) {
  const { phone, computer } = scene
  phone.step('the computer takes the key away, and is paired again')
  await computer.forgetDevices()
  await phone.see(note(`${name} no longer knows this device.`))
  await phone.tap(PAIR_AGAIN)
  await phone.answerAlert('Don’t Allow')
  await connectByLink(scene, await computer.link())
  await phone.tap(button(`Open ${SPACES[0]}`))
  await phone.seeGone(PAIR_AGAIN)
  await isBack(scene, NEWS[2])
}
