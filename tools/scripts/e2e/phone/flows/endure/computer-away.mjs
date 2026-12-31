import { freePort } from '../../../lib/instance.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { SPACES, THREADS } from '../../computer/household.mjs'
import { button, id, note, row, says } from '../../driver/target.mjs'
import { WELCOME, connectByLink, nameIn, openSpace, pairedPhones } from '../../moves/connect.mjs'

const NEWS = ['Feed the cat', 'Close the windows', 'Water the lawn', 'Lock the shed']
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
    await loseTheKeyWhileClosed(scene, nameIn(link))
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
  await phone.see(noKey(name))
  await phone.tap(PAIR_AGAIN)
  await phone.answerAlert('Don’t Allow')
  await pairAgain(scene, NEWS[2])
}

async function loseTheKeyWhileClosed(scene, name) {
  const { phone, computer } = scene
  phone.step('the computer takes the key away while the app is closed')
  await phone.terminate()
  await computer.forgetDevices()
  await phone.launch()
  await phone.see(noKey(name))
  await phone.seeGone(says('Reconnecting'))
  await phone.tap(PAIR_AGAIN)
  await pairAgain(scene, NEWS[3])
}

const noKey = (name) => note(`${name} no longer knows this device.`)

async function pairAgain(scene, title) {
  const { phone, computer } = scene
  await connectByLink(scene, await computer.link())
  await phone.tap(button(`Open ${SPACES[0]}`))
  await phone.seeGone(PAIR_AGAIN)
  await isBack(scene, title)
  assertEqual(await pairedPhones(computer), 1, 'the computer lists the phone once')
}
