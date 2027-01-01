import { FOLDERS, THREADS } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { row } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { A_MOMENT, carrying } from '../../moves/carry.mjs'
import { start } from '../../moves/connect.mjs'
import { LIST_BACK, inFolder, openFolder } from '../../moves/walk.mjs'

const [PLANS, SUMMER] = FOLDERS
const ALERT = { role: 'alert' }
const TAP_SPEED = 400
const A_TAP = 0.08
const SECOND_FINGER_STARTS = 2.6
const UNTIL_IT_IS_OPEN = 1.8
const ASIDE = 60

export default {
  name: 'two-fingers',
  family: 'iPhone',
  async run(scene) {
    const { phone, agent, household } = scene
    await start(scene)
    await openFolder(phone, PLANS)
    const inside = middleOf(await phone.read(row(SUMMER)))
    await phone.tap(LIST_BACK)
    await phone.see(row(THREADS.resting))
    const from = middleOf(await phone.read(row(THREADS.resting)))
    const folder = middleOf(await phone.read(row(PLANS)))
    const waiting = { x: from.x + ASIDE, y: from.y, lies: UNTIL_IT_IS_OPEN }
    const opening = { ...folder, rests: A_TAP }
    phone.step('one finger carries a thread, the other opens a folder')
    await phone.move([
      { starts: 0, ...carrying(from, waiting, { ...inside, lies: A_MOMENT }) },
      { starts: SECOND_FINGER_STARTS, speed: TAP_SPEED, points: [opening] },
    ])
    assert(
      !(await phone.has(ALERT)),
      'the second finger opens the folder, and no entry of iOS’s menu',
    )
    await phone.see(inFolder(PLANS))
    await agent.staysIn(household.threads.resting, household.folders[SUMMER])
    await openFolder(phone, SUMMER)
    await phone.see(row(THREADS.resting))
  },
}
