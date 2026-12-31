import { join } from 'node:path'
import { assertEqual } from '../../lib/wait.mjs'
import { KEYBOARD, id } from '../driver/target.mjs'

const RETURN = 'return'
const EAR_NAME = 'ear'
export const EAR = `../../${EAR_NAME}`
const earOn = (computer) => join(computer.root, EAR_NAME)
export const TERMINAL = id('terminal')

export async function openCode(phone) {
  await phone.tap(id('open-code-thread'))
  await phone.see(id('title-code'))
}

export async function openFile(phone, folder, name) {
  await phone.tap(id('open-files-code'))
  await phone.see(id(`file ${folder}`))
  await phone.tap(id(`file ${folder}`))
  await phone.see(id(`file ${folder}/${name}`))
  await phone.tap(id(`file ${folder}/${name}`))
  await phone.see({ idStart: 'tab ', label: name, state: 'selected' })
}

export async function openTerminal(phone) {
  await phone.tap(id('open terminal'))
  await phone.see(TERMINAL)
  await phone.tap(TERMINAL)
  await phone.see(KEYBOARD)
}

export async function run(phone, command) {
  await phone.type(command)
  await phone.press(RETURN)
}

export async function writes({ computer }, text, act) {
  const [heard] = await Promise.all([computer.machine.hear(earOn(computer)), act()])
  assertEqual(heard.trim(), text, 'what the terminal wrote')
}

export const makeEar = ({ computer }) => computer.machine.makeEar(earOn(computer))
