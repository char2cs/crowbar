import { SPACES, THREADS } from '../../computer/household.mjs'
import { id, row, says, title } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { openCode } from '../../moves/code.mjs'
import { WELCOME, followLink, nameIn, openSpace } from '../../moves/connect.mjs'
import { PAPER, inThread, openThread } from '../../moves/walk.mjs'

const PARTS = ['The yard is long,', ' the leaves are many,', ' and now it is clean.']
const FINGER_RESTS = 2
const OFFLINE = says('You are offline')
const CAPSULE = id('capsule')

export default {
  name: 'network',
  family: 'iPhone',
  async run(scene) {
    await loseItWhileScanning(scene)
    await openSpace(scene, SPACES[0])
    await loseItDuringAnAnswer(scene)
    await openCode(scene.phone)
    await loseItOn(scene, 'the code page')
    await scene.phone.tap(id('back-code'))
    await scene.phone.see(inThread(THREADS.working))
    await loseItDuringASlide(scene)
    await loseItOn(scene, 'the list')
  },
}

async function loseItWhileScanning(scene) {
  const { phone, computer } = scene
  const link = await computer.link()
  await phone.launch()
  await phone.see(WELCOME)
  await computer.detour.cut()
  await followLink(scene, link)
  await phone.see(says(`Can’t reach ${nameIn(link)}`))
  await computer.detour.comeBack()
  await phone.tap(id('again'))
  await phone.see(title(`${nameIn(link)} is connected`))
}

async function loseItDuringAnAnswer({ phone, computer, agent, household }) {
  const thread = household.threads.working
  await openThread(phone, THREADS.working)
  await phone.see(PAPER)
  await agent.write(thread, PARTS[0])
  await phone.reads(PARTS[0])
  phone.step('the network goes while the agent writes')
  await computer.detour.cut()
  await agent.write(thread, PARTS[1], 1)
  await phone.see(OFFLINE)
  await computer.detour.comeBack()
  await phone.reads(PARTS.slice(0, 2).join(''))
  await phone.seeGone(OFFLINE)
  await agent.finish(thread, PARTS.join(''))
  await phone.reads(PARTS.join(''))
  assertEqual(await agent.messages(thread), [THREADS.working], 'my message is there once')
}

async function loseItOn({ phone, computer }, page) {
  phone.step(`the network goes on ${page}`)
  const name = nameIn(await computer.link())
  await computer.detour.cut()
  await phone.see({ ...CAPSULE, label: `Reconnecting to ${name}` })
  await computer.detour.comeBack()
  await phone.see({ ...CAPSULE, label: `Connected to ${name}` })
  await phone.seeGone(CAPSULE)
}

async function loseItDuringASlide({ phone, computer, agent, household }) {
  phone.step('the network goes while the finger holds the page')
  const slide = phone.slide('right', { rests: FINGER_RESTS })
  await computer.detour.cut()
  await slide
  await computer.detour.comeBack()
  await phone.see(row(THREADS.working))
  const spaceId = household.spaces[SPACES[0]]
  await agent.rest({ spaceId }, 'Feed the cat')
  await phone.see(row('Feed the cat'))
}
