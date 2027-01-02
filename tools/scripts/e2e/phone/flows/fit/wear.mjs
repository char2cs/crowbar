import { mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { THREADS } from '../../computer/household.mjs'
import { id, row } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { lightOf } from '../../film/film.mjs'
import { start } from '../../moves/connect.mjs'
import { openHosts, openThread } from '../../moves/walk.mjs'

const LARGEST = 'accessibility-extra-extra-extra-large'
const SHEET_ROW = id('root:terminal')
const MUCH_DARKER = 60

export default {
  name: 'wear',
  async run(scene) {
    const { phone, simulator } = scene
    await start(scene)
    await openHosts(phone)
    await phone.tap(id('rail-settings'))
    await phone.see(SHEET_ROW)
    const small = await phone.read(SHEET_ROW)
    const bright = await light(scene, 'bright')
    phone.step('the largest text, less movement and the dark while the sheet is open')
    await simulator.wear({ text: LARGEST, reducesMotion: true })
    await phone.see(SHEET_ROW)
    const large = await phone.read(SHEET_ROW)
    assert(large.area.height > small.area.height, 'the row of the sheet grew with the text')
    await simulator.wear({ look: 'dark' })
    await phone.see(SHEET_ROW)
    const dark = await light(scene, 'dark')
    assert(bright - dark > MUCH_DARKER, `the screen turned dark: ${bright} to ${dark}`)
    await phone.tap(id('close'))
    await phone.seeGone(SHEET_ROW)
    await goOn(phone)
  },
}

async function light({ phone, folder }, name) {
  mkdirSync(folder, { recursive: true })
  const file = join(folder, `${name}.png`)
  await phone.picture(file)
  return lightOf(file)
}

async function goOn(phone) {
  phone.step('everything still opens')
  if (await phone.has(id('shut-strip'))) await phone.tap(id('shut-strip'))
  await phone.seeGone(id('shut-strip'))
  await phone.see({ idStart: 'row ' })
  await openThread(phone, THREADS.finished)
  await phone.tap(id('back-thread'))
  await phone.see(row(THREADS.finished))
}
