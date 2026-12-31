import { QUESTION, THREADS } from '../../computer/household.mjs'
import { row, says, words } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { THREAD_BACK, openThread } from '../../moves/walk.mjs'

const ASKS = says('is waiting for your answer')
const WAITS = {
  idStart: 'working ',
  label: THREADS.asking,
  value: 'Waiting for you',
}
const WORKS = { ...WAITS, value: 'Working' }
const DONE = 'The gate is open.'

export default {
  name: 'answer-agent',
  family: 'iPhone',
  async run(scene) {
    const { phone, agent, household } = scene
    await start(scene)
    await phone.see(WAITS)
    await phone.see({ ...WORKS, label: THREADS.working })
    await openThread(phone, THREADS.asking)
    await phone.see(ASKS)
    await phone.see(words(QUESTION))
    await phone.tap({ says: 'Allow', role: 'button' })
    const { status, text } = await household.answered
    assertEqual(status, 200, 'the agent has its answer')
    assert(text.includes('"behavior":"allow"'), `the agent was told: ${text}`)
    await phone.seeGone(ASKS)
    await phone.tap(THREAD_BACK)
    phone.step('the list says that the agent goes on, and then that it is done')
    await phone.see(WORKS)
    await agent.finish(household.threads.asking, DONE)
    await phone.seeGone({ idStart: 'working ', label: THREADS.asking })
    await phone.see(row(THREADS.asking))
    await openThread(phone, THREADS.asking)
    await phone.see(words(DONE))
  },
}
