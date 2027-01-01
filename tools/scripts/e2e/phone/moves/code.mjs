import { join } from 'node:path'
import { assert, assertEqual } from '../../lib/wait.mjs'
import { middleOf } from '../driver/phone.mjs'
import { KEYBOARD, id } from '../driver/target.mjs'
import { isWhole } from './pages.mjs'

export const RETURN = '\n'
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

export async function pressKey(phone, name) {
  await phone.see(KEYBOARD)
  const screen = await phone.list()
  const key = screen.parts.find((part) => part.id === name)
  assert(key, `the row of keys has “${name}”`)
  if (!isWhole(key, screen)) await bringKey(phone, key, screen)
  await phone.tap(id(name))
}

async function bringKey(phone, key, { area }) {
  const way = key.area.x < area.x ? 'right' : 'left'
  await phone.slide(way, { at: (middleOf(key).y - area.y) / area.height })
  const screen = await phone.list()
  const now = screen.parts.find((part) => part.id === key.id)
  const moved = `it stood at ${key.area.x} and stands at ${now?.area.x}`
  assert(now && isWhole(now, screen), `the row of keys follows a finger to “${key.id}”: ${moved}`)
}

export async function run(phone, command) {
  await phone.type(`${command}${RETURN}`)
}

export async function writes({ computer }, text, act) {
  const [heard] = await Promise.all([computer.machine.hear(earOn(computer)), act()])
  assertEqual(heard.trim(), text, 'what the terminal wrote')
}

export const makeEar = ({ computer }) => computer.machine.makeEar(earOn(computer))
