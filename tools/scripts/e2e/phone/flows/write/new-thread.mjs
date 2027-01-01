import { BRANCHES, FOLDERS, REPOSITORY, SPACES, threadOf } from '../../computer/household.mjs'
import { id, words } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { THREAD_BACK, inFolder, openFolder } from '../../moves/walk.mjs'
import {
  chooseTheModel,
  openNewThread,
  openNewThreadBeside,
  sendFirst,
} from '../../moves/write.mjs'

const MODEL = 'opus'
const [PLANS] = FOLDERS
const [LAMP] = BRANCHES

export default {
  name: 'new-thread',
  async run(scene) {
    const { phone, household } = scene
    await start(scene)
    await openFolder(phone, PLANS)
    await openNewThread(phone)
    await chooseTheModel(phone, MODEL)
    const pears = {
      message: 'Plant three pear trees',
      answer: 'They stand by the wall.',
    }
    const planted = await talk(scene, pears, household.folders[PLANS])
    assertEqual(planted.launchModel ?? planted.model, MODEL, 'the thread runs the chosen model')
    await goHome(phone, PLANS)
    phone.step('the same on a branch')
    await openFolder(phone, REPOSITORY)
    await openNewThreadBeside(phone, threadOf(LAMP))
    const oil = {
      message: 'Fill the lamp with oil',
      answer: 'It burns until Sunday.',
    }
    await talk(scene, oil, household.branches[LAMP])
  },
}

const asHeading = (firstLine) => `# ${firstLine}`

async function talk(scene, { message, answer }, folderId) {
  const { phone, agent, household } = scene
  const { thread, added } = await sendFirst(scene, household.spaces[SPACES[0]], message)
  await phone.see(words(message))
  await agent.finish(thread, answer)
  await phone.reads(answer)
  const arrived = await agent.arrived(thread)
  assertEqual(
    arrived.map(({ text }) => text),
    [asHeading(message)],
    `the message arrived once; the computer has ${JSON.stringify(arrived)}`,
  )
  assertEqual((await added()).length, 1, 'one thread was made')
  assertEqual(await agent.placeOf(thread), folderId, 'the thread is where it was begun')
  return agent.thread(thread)
}

async function goHome(phone, folder) {
  await phone.tap(THREAD_BACK)
  await phone.see(inFolder(folder))
  await phone.tap(id('back'))
  await phone.seeGone(inFolder(folder))
}
