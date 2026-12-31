import { SPACES, THREADS } from '../../computer/household.mjs'
import { id, row, says, title, words } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { WELCOME, followLink, nameIn, openSpace } from '../../moves/connect.mjs'
import { PAPER, openThread } from '../../moves/walk.mjs'

const PARTS = ['The yard is long,', ' the leaves are many,', ' and now it is clean.']
const FINGER_RESTS = 2

export default {
  name: 'network',
  family: 'iPhone',
  async run(scene) {
    await loseItWhileScanning(scene)
    await openSpace(scene, SPACES[0])
    await loseItDuringAnAnswer(scene)
    await loseItDuringASlide(scene)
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
  await phone.see(words(PARTS[0]))
  phone.step('the network goes while the agent writes')
  await computer.detour.cut()
  await agent.write(thread, PARTS[1], 1)
  await phone.see(says('Reconnecting to'))
  await computer.detour.comeBack()
  await phone.see(words(PARTS[1].trim()))
  await phone.seeGone(says('Reconnecting to'))
  await agent.finish(thread, PARTS.join(''))
  await phone.see(words(PARTS[2].trim()))
  assertEqual(await agent.messages(thread), [THREADS.working], 'my message is there once')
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
