import { join } from 'node:path'
import { BRANCHES, REPOSITORY } from '../../computer/household.mjs'
import { button, id, row, says } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { bring } from '../../moves/walk.mjs'

const [LAMP] = BRANCHES
const LOST = says('1 uncommitted file')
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
    await bring(phone, row(REPOSITORY))
    phone.step('open a dialog of an extension and go to its second step')
    await phone.hold(row(REPOSITORY))
    await phone.see('Delete Repo')
    await phone.tap('Delete Repo')
    await phone.see(says(`Repository “${REPOSITORY}”`))
    await phone.tap(SURE)
    await phone.see(LOST)
    await phone.see(SURER)
    phone.step('leave for a moment')
    await phone.leave()
    await phone.comeBack()
    assert(!(await phone.has(RECONNECTING)), 'nothing says “Reconnecting”')
    await phone.see(LOST)
    await phone.see(SURER)
    assert(!(await phone.has(RECONNECTING)), 'nothing says “Reconnecting” later either')
    await phone.tap(id('dialog-cancel'))
    await phone.seeGone(SURER)
    await phone.see(row(REPOSITORY))
    assert(await household.folderFor(LAMP), 'the branch is still there')
  },
}
