import { BRANCHES, FOLDERS, SPACES } from '../../computer/household.mjs'
import { id, says, words } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { THREAD_BACK, inFolder, openFolder, openThreadsIn } from '../../moves/walk.mjs'
import { openNewThread, sendFirst } from '../../moves/write.mjs'

const MODEL = 'opus'
const [PLANS] = FOLDERS
const [LAMP] = BRANCHES
const PICKER = { says: 'Agent: E2E Stub', role: 'button' }

export default {
  name: 'new-thread',
  async run(scene) {
    const { phone, household } = scene
    await start(scene)
    await openFolder(phone, PLANS)
    await openNewThread(phone)
    await chooseTheModel(phone)
    const pears = {
      message: 'Plant three pear trees',
      answer: 'They stand by the wall.',
    }
    const planted = await talk(scene, pears, household.folders[PLANS])
    assertEqual(planted.launchModel ?? planted.model, MODEL, 'the thread runs the chosen model')
    await goHome(phone, PLANS)
    phone.step('the same on a branch')
    await openThreadsIn(phone, LAMP)
    await openNewThread(phone)
    const oil = {
      message: 'Fill the lamp with oil',
      answer: 'It burns until Sunday.',
    }
    await talk(scene, oil, household.branches[LAMP])
  },
}

async function chooseTheModel(phone) {
  phone.step(`choose the model ${MODEL}`)
  await phone.see(PICKER)
  await phone.tap(PICKER)
  await phone.see(id(MODEL))
  await phone.tap(id(MODEL))
  await phone.see({ id: MODEL, state: 'selected' })
  await phone.tap(id('close'))
  await phone.see(says(`model ${MODEL}`))
}

async function talk(scene, { message, answer }, folderId) {
  const { phone, agent, household } = scene
  const { thread, added } = await sendFirst(scene, household.spaces[SPACES[0]], message)
  await phone.see(words(message))
  await agent.finish(thread, answer)
  await phone.see(words(answer))
  assertEqual(await agent.messages(thread), [message], 'the message arrived once')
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
