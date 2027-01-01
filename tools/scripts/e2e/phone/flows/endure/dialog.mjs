import { join } from 'node:path'
import { BRANCHES, REPOSITORY, threadOf } from '../../computer/household.mjs'
import { button, id, row, says } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { bring, openFolder } from '../../moves/walk.mjs'

const [LAMP] = BRANCHES
const LOST = says('1 uncommitted file')
const BOX = says(`Also delete branch ${LAMP}`)
const TICKED = { ...BOX, value: '1' }
const SURE = button('Delete repository')
const SURER = button('Delete anyway')
const RECONNECTING = says('Reconnecting')

export default {
  name: 'dialog',
  family: 'iPhone',
  async run(scene) {
    const { phone, computer, household } = scene
    const { path: folder } = await household.folderFor(LAMP)
    await computer.machine.write(join(folder, 'src/spare.txt'), 'dark\n')
    await start(scene)
    await askForTheRepository(phone)
    await openFolder(phone, REPOSITORY)
    await askForTheBranch(phone)
    assert(await household.folderFor(LAMP), 'the branch is still there')
  },
}

async function askForTheRepository(phone) {
  await bring(phone, row(REPOSITORY))
  phone.step('open the dialog of a repository and go to its second step')
  await choose(phone, row(REPOSITORY), 'Delete Repo')
  await phone.see(says(`Repository “${REPOSITORY}”`))
  await phone.tap(SURE)
  await outlivesAMoment(phone, [LOST, SURER])
  await phone.see(row(REPOSITORY))
}

async function askForTheBranch(phone) {
  phone.step('open the dialog of a branch and tick its box')
  await choose(phone, row(threadOf(LAMP)), 'Discard…')
  await phone.see(LOST)
  await phone.tap(BOX)
  await outlivesAMoment(phone, [TICKED, LOST])
  await phone.see(row(threadOf(LAMP)))
}

async function choose(phone, held, entry) {
  await phone.hold(held)
  await phone.see(entry)
  await phone.tap(entry)
}

async function outlivesAMoment(phone, parts) {
  for (const part of parts) await phone.see(part)
  phone.step('leave for a moment')
  await phone.leave()
  await phone.comeBack()
  assert(!(await phone.has(RECONNECTING)), 'nothing says “Reconnecting”')
  for (const part of parts) await phone.see(part)
  assert(!(await phone.has(RECONNECTING)), 'nothing says “Reconnecting” later either')
  await phone.tap(id('dialog-cancel'))
  for (const part of parts) await phone.seeGone(part)
}
