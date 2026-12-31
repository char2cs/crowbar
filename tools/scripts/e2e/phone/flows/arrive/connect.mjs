import { SPACES, THREADS } from '../../computer/household.mjs'
import { button, id, note, says, title } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import {
  HERE,
  WELCOME,
  comeToTheCode,
  connectByLink,
  nameIn,
  openSpace,
  pairedPhones,
  typeAddress,
} from '../../moves/connect.mjs'
import { openThread } from '../../moves/walk.mjs'

const CAMERA_OFF = says('The camera is off. Allow it for Crowbar in iOS Settings')
const WRONG_CODE = '000000'
const NO_ADDRESS = 'studio:port'

export default {
  name: 'connect',
  async run(scene) {
    await scanAndOpenAThread(scene)
    await pairAgain(scene)
    await typeEverything(scene)
    await meetAnotherComputer(scene)
  },
}

async function scanAndOpenAThread(scene) {
  const { phone, computer, simulator } = scene
  phone.step('a fresh install, and a link nobody asked for')
  await phone.launch()
  await phone.see(WELCOME)
  const link = await computer.link()
  await simulator.open(link)
  await phone.see(`Connect to ${nameIn(link)}?`)
  await phone.tap('Cancel')
  await phone.see(WELCOME)
  await phone.see(id('connect'))
  assertEqual(await pairedPhones(computer), 0, 'a link that was refused connects nothing')
  await connectByLink(scene, link)
  await openSpace(scene, SPACES[0])
  await openThread(phone, THREADS.resting)
  assertEqual(await pairedPhones(computer), 1, 'the computer lists one phone')
}

async function pairAgain(scene) {
  const { phone, computer } = scene
  phone.step('the same phone takes another code of this computer')
  await connectByLink(scene, await computer.link())
  await phone.tap(button(`Open ${SPACES[0]}`))
  await openThread(phone, THREADS.finished)
  assertEqual(await pairedPhones(computer), 1, 'the computer still lists one phone')
}

async function typeEverything(scene) {
  const { phone, computer } = scene
  phone.step('the same by typing, with the camera refused')
  await beginWithoutACamera(scene, 'Don’t Allow')
  await typeAddress(phone, NO_ADDRESS)
  await phone.see(says('A port is a number from 1 to 65535.'))
  for (const _ of NO_ADDRESS) await phone.press('delete')
  const { code, name, serverFingerprint } = await computer.code()
  await comeToTheCode(phone, { computer, serverFingerprint })
  await phone.type(WRONG_CODE)
  await phone.see(says('That code didn’t work'))
  await phone.type(code)
  await phone.see(title(`${name} is connected`))
  await openSpace(scene, SPACES[1])
  await openThread(phone, THREADS.elsewhere)
  assertEqual(await pairedPhones(computer), 2, 'a phone that was erased is another one')
}

async function meetAnotherComputer(scene) {
  const { phone, computer } = scene
  phone.step('the camera is allowed but there is none, and another computer answers')
  await beginWithoutACamera(scene, 'Allow')
  await typeAddress(phone, `${HERE}:${computer.detour.port}`)
  await phone.tap(id('differs'))
  await phone.see(note('Then this address leads to another computer. Check it.'))
}

async function beginWithoutACamera({ phone, install }, answer) {
  await phone.terminate()
  await install()
  await phone.launch()
  await phone.see(WELCOME)
  await phone.tap(id('connect'))
  await phone.answerAlert(answer)
  await phone.see(CAMERA_OFF)
}
