import { BRANCHES } from '../../computer/household.mjs'
import { KEYBOARD, field, id } from '../../driver/target.mjs'
import { start } from '../../moves/connect.mjs'
import { openCode, openFile } from '../../moves/code.mjs'
import { openBranch } from '../../moves/walk.mjs'

const [LAMP] = BRANCHES
const FOLDER = 'src'
const FILE = 'lamp.txt'
const REVIEW = { idStart: 'tab ', label: 'Branch review' }
const COMMENT = field('Leave a comment')
const BEFORE = 'The lamp'
const AFTER = ' is bright'

export default {
  name: 'web-tab',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openBranch(phone, LAMP)
    await openCode(phone)
    await phone.tap(id('open git.review'))
    await phone.see({ ...REVIEW, state: 'selected' })
    await write(phone, BEFORE, BEFORE)
    await openFile(phone, FOLDER, FILE)
    phone.step('go back to the web tab, and touch it')
    await phone.tap(REVIEW)
    await phone.see({ ...REVIEW, state: 'selected' })
    await phone.see({ ...COMMENT, value: BEFORE })
    await write(phone, AFTER, BEFORE + AFTER)
  },
}

async function write(phone, text, whole) {
  await phone.see(COMMENT)
  await phone.tap(COMMENT)
  await phone.see(KEYBOARD)
  await phone.type(text)
  await phone.see({ ...COMMENT, value: whole })
}
