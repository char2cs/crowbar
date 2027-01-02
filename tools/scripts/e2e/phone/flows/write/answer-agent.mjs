import { QUESTION, THREADS } from '../../computer/household.mjs'
import { row, says, words } from '../../driver/target.mjs'
import { assert, assertEqual } from '../../../lib/wait.mjs'
import { WAITING, WORKING, running, runningAs } from '../../moves/card.mjs'
import { start } from '../../moves/connect.mjs'
import { THREAD_BACK, openThread } from '../../moves/walk.mjs'

const ASKS = says('is waiting for your answer')
const WAITS = runningAs(THREADS.asking, WAITING)
const WORKS = runningAs(THREADS.asking, WORKING)
const DONE = 'The gate is open.'

export default {
  name: 'answer-agent',
  async run(scene) {
    const { phone, agent, household } = scene
    await start(scene)
    await phone.see(WAITS)
    await phone.see(runningAs(THREADS.working, WORKING))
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
    await phone.seeGone(running(THREADS.asking))
    await phone.see(row(THREADS.asking))
    await openThread(phone, THREADS.asking)
    await phone.reads(DONE)
  },
}
