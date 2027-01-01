import { FOLDERS, SPACES, THREADS } from '../../computer/household.mjs'
import { REST } from '../../driver/phone.mjs'
import { row } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import { chosenSpace, start } from '../../moves/connect.mjs'
import { LIST_BACK, THREAD_BACK, inFolder, openFolder, openThread } from '../../moves/walk.mjs'

const [PLANS, SUMMER, JULY] = FOLDERS
const A_LITTLE = 0.3
const TO_STAND = 0.4

export default {
  name: 'folders',
  family: 'iPhone',
  async run(scene) {
    const { phone, household } = scene
    await start(scene)
    await walkDown(phone, FOLDERS)
    await back(phone, 'by swiping as soon as the page is there', () => phone.slide('right'), SUMMER)
    await openFolder(phone, JULY, REST)
    await back(phone, 'by swiping when everything rests', () => phone.slide('right'), SUMMER)
    await openFolder(phone, JULY)
    await back(phone, 'by the button', () => phone.tap(LIST_BACK), SUMMER)
    await back(phone, 'once more', () => phone.tap(LIST_BACK), PLANS)
    await halfWay(phone)
    await phone.slide('right')
    await phone.seeGone(LIST_BACK)
    await phone.see(chosenSpace(household.spaces[SPACES[0]]))
    await phone.see(row(PLANS))
    await walkDown(phone, FOLDERS)
    await returnFromAThread(phone)
  },
}

async function walkDown(phone, names) {
  phone.step('down three folders')
  for (const name of names) await openFolder(phone, name)
  await phone.see(row(THREADS.deep))
}

async function back(phone, how, goBack, name) {
  phone.step(`back ${how}`)
  await goBack()
  await phone.see(inFolder(name))
}

async function halfWay(phone) {
  phone.step('half-way and back again')
  const before = await phone.read(row(SUMMER))
  const slides = [{ share: A_LITTLE }, { returns: true }]
  for (const slide of slides) {
    await phone.slide('right', { ...slide, rests: TO_STAND })
    await phone.see(inFolder(PLANS))
    const after = await phone.read(row(SUMMER))
    assertEqual(after.area, before.area, `${SUMMER} stands where it stood`)
  }
}

async function returnFromAThread(phone) {
  for (const goBack of [() => phone.slide('right'), () => phone.tap(THREAD_BACK)]) {
    await openThread(phone, THREADS.deep)
    await goBack()
    await phone.see(row(THREADS.deep))
    await phone.see(inFolder(JULY))
  }
}
