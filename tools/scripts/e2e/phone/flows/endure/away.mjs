import { FOLDERS, THREADS } from '../../computer/household.mjs'
import { row } from '../../driver/target.mjs'
import { start } from '../../moves/connect.mjs'
import {
  EMPTY_PAPER,
  THREAD_BACK,
  inFolder,
  inThread,
  openFolder,
  openThread,
  writeDraft,
} from '../../moves/walk.mjs'

const DRAFT = 'They nest under the roof, and'

export default {
  name: 'away',
  family: 'iPhone',
  async run(scene) {
    const { phone, simulator, computer } = scene
    await start(scene)
    for (const name of FOLDERS) await openFolder(phone, name)
    await openThread(phone, THREADS.deep)
    await writeDraft(phone, DRAFT)
    await leaveAndReturn(phone, 'for a second', async () => {})
    await leaveAndReturn(phone, 'for an hour: the connections are gone', async () => {
      computer.detour.dropConnections()
    })
    phone.step('leave until iOS ends the app: its process is ended in the background')
    await phone.leave()
    await simulator.endApp()
    await phone.launch()
    await isWhereIWas(phone)
    await phone.tap(THREAD_BACK)
    await phone.see(inFolder(FOLDERS.at(-1)))
    await phone.see(row(THREADS.deep))
  },
}

async function leaveAndReturn(phone, what, meanwhile) {
  phone.step(`leave ${what}`)
  await phone.leave()
  await meanwhile()
  await phone.comeBack()
  await isWhereIWas(phone)
}

async function isWhereIWas(phone) {
  await phone.see(inThread(THREADS.deep))
  await phone.see({ ...EMPTY_PAPER, value: DRAFT })
}
