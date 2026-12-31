import { FOLDERS, THREADS } from '../../computer/household.mjs'
import { button, id } from '../../driver/target.mjs'
import { start } from '../../moves/connect.mjs'
import { THREAD_BACK, inFolder, openFolder, openThread } from '../../moves/walk.mjs'
import { chooseTheModel, chosenModel, openNewThread } from '../../moves/write.mjs'

const MODEL = 'opus'
const [PLANS] = FOLDERS
const LOOKED_AT = [THREADS.resting, THREADS.finished, THREADS.failed, THREADS.working]
const PHOTO = { role: 'image', says: 'Photo' }
const ATTACHED = { role: 'button', says: 'Remove ' }

export default {
  name: 'unsent-thread',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openFolder(phone, PLANS)
    await openNewThread(phone)
    await chooseTheModel(phone, MODEL)
    const { label } = await attachAPhoto(phone)
    await phone.tap(THREAD_BACK)
    await phone.see(inFolder(PLANS))
    await phone.tap(id('back'))
    await phone.seeGone(inFolder(PLANS))
    for (const title of LOOKED_AT) await lookAt(phone, title)
    phone.step('return to the thread that was not sent')
    await openFolder(phone, PLANS)
    await openNewThread(phone)
    await phone.see(button(label))
    await phone.see(chosenModel(MODEL))
  },
}

async function attachAPhoto(phone) {
  phone.step('attach a photo')
  await phone.tap(button('Attach'))
  await phone.see(id('photos'))
  await phone.tap(id('photos'))
  await phone.see(PHOTO)
  await phone.tap(PHOTO)
  await phone.tap(button('Add'))
  await phone.see(ATTACHED)
  return phone.read(ATTACHED)
}

async function lookAt(phone, title) {
  await openThread(phone, title)
  await phone.tap(THREAD_BACK)
  await phone.seeGone(THREAD_BACK)
}
