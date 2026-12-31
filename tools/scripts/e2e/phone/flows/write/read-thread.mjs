import { ANSWER, THREADS } from '../../computer/household.mjs'
import { words } from '../../driver/target.mjs'
import { start } from '../../moves/connect.mjs'
import { openThread } from '../../moves/walk.mjs'

const NEXT_QUESTION = 'And the rowing boat?'
const NEXT_ANSWER = 'The rowing boat is Tern.'

export default {
  name: 'read-thread',
  async run(scene) {
    const { phone, agent, household } = scene
    await start(scene)
    await openThread(phone, THREADS.finished)
    await phone.see(words(THREADS.finished))
    await phone.see(words(ANSWER))
    phone.step('the agent writes on while the thread is open')
    await agent.hear(household.threads.finished, NEXT_QUESTION)
    await phone.see(words(NEXT_QUESTION))
    await agent.finish(household.threads.finished, NEXT_ANSWER)
    await phone.see(words(NEXT_ANSWER))
    await phone.see(words(ANSWER))
  },
}
