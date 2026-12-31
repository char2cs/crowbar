import { join } from 'node:path'
import { BRANCHES, REPOSITORY, threadOf } from '../../computer/household.mjs'
import { id, row, says } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { start } from '../../moves/connect.mjs'
import { openFolder } from '../../moves/walk.mjs'

const [LAMP] = BRANCHES
const LOST = says('1 uncommitted file')
const BOX = says(`Also delete branch ${LAMP}`)
const TICKED = { ...BOX, value: '1' }
const RECONNECTING = says('Reconnecting')

export default {
  name: 'dialog',
  family: 'iPhone',
  async run(scene) {
    const { phone, computer, household } = scene
    const { path: folder } = await household.folderFor(LAMP)
    await computer.machine.write(join(folder, 'src/spare.txt'), 'dark\n')
    await start(scene)
    await openFolder(phone, REPOSITORY)
    phone.step('open a dialog of an extension and tick its box')
    await phone.hold(row(threadOf(LAMP)))
    await phone.see('Discard…')
    await phone.tap('Discard…')
    await phone.see(LOST)
    await phone.tap(BOX)
    await phone.see(TICKED)
    phone.step('leave for a moment')
    await phone.leave()
    await phone.comeBack()
    assert(!(await phone.has(RECONNECTING)), 'nothing says “Reconnecting”')
    await phone.see(TICKED)
    await phone.see(LOST)
    assert(!(await phone.has(RECONNECTING)), 'nothing says “Reconnecting” later either')
    await phone.tap(id('dialog-cancel'))
    await phone.see(row(threadOf(LAMP)))
  },
}
