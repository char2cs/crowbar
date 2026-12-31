import { SPACES } from '../computer/household.mjs'
import { words } from '../driver/target.mjs'
import { assertEqual } from '../../lib/wait.mjs'
import { start } from '../moves/connect.mjs'
import { startThread } from '../moves/write.mjs'

const FIRST_MESSAGE = 'Plant three pear trees'
const ANSWER = 'They stand by the wall.'

export default {
  name: 'new-thread',
  async run(scene) {
    const { phone, agent, computer, household } = scene
    const spaceId = household.spaces[SPACES[0]]
    const listed = () => computer.daemon.get(`/v1/spaces/${spaceId}/threads`)
    const before = new Set((await listed()).map((thread) => thread.id))
    await start(scene)
    await startThread(phone, FIRST_MESSAGE)
    await phone.see(words(FIRST_MESSAGE))
    const { id } = await computer.news.until('start the new thread', async () => {
      return (await listed()).find((thread) => !before.has(thread.id))
    })
    const thread = await agent.pickUp({ id, spaceId }, FIRST_MESSAGE)
    await agent.finish(thread, ANSWER)
    await phone.see(words(ANSWER))
    assertEqual(await agent.messages(thread), [FIRST_MESSAGE], 'the message arrived once')
    const added = (await listed()).filter((one) => !before.has(one.id))
    assertEqual(added.length, 1, 'one thread was made')
  },
}
