import { middleOf } from '../driver/phone.mjs'
import { REPOSITORY } from '../computer/household.mjs'
import { KEYBOARD, button, field, id, row } from '../driver/target.mjs'

const ABOVE_THE_BUTTONS = 120
const LOW = 0.75
const HIGH = 0.4
const SCROLL_SPEED = 700
const TO_STAND = 0.3

export const LIST_BACK = id('back')
export const THREAD_BACK = id('back-thread')
export const PAPER = field('Message the agent')
export const EMPTY_PAPER = field('Describe the change')
export const inFolder = (name) => ({ id: 'title', label: name })
export const inThread = (title) => ({ id: 'title-thread', says: title })

export async function openThread(phone, title) {
  await bring(phone, row(title))
  await phone.tap(row(title))
  await phone.see(inThread(title))
}

export async function openFolder(phone, name) {
  await bring(phone, row(name))
  await phone.tap(row(name))
  await phone.see(inFolder(name))
}

async function openThreadsIn(phone, name) {
  const inside = button(`Threads in ${name}`)
  await bring(phone, inside)
  await phone.tap(inside)
  await phone.see(inFolder(name))
}

export async function openBranch(phone, name) {
  await openFolder(phone, REPOSITORY)
  await openThreadsIn(phone, name)
}

export async function openHosts(phone) {
  await phone.tap(id('hosts'))
  await phone.see(id('rail-settings'))
}

export async function writeDraft(phone, text) {
  await phone.see(EMPTY_PAPER)
  await phone.tap(EMPTY_PAPER)
  await phone.see(KEYBOARD)
  await phone.type(text)
  await phone.see({ ...EMPTY_PAPER, value: text })
}

export async function bring(phone, target) {
  await phone.see({ idStart: 'row ' })
  let before = null
  while (!(await isInReach(phone, target))) {
    const places = placesOf(await phone.list())
    if (places === before) return phone.see(target)
    before = places
    await scrollOn(phone)
  }
}

async function isInReach(phone, target) {
  if (!(await phone.has(target))) return false
  const { area } = await phone.list()
  const part = await phone.read(target)
  return part.area.y + part.area.height < area.y + area.height - ABOVE_THE_BUTTONS
}

const rowsIn = (screen) => screen.parts.filter((part) => part.id.startsWith('row '))
const placesOf = (screen) =>
  rowsIn(screen)
    .map((part) => `${part.id} ${part.area.y}`)
    .join()

async function scrollOn(phone) {
  const screen = await phone.list()
  const { x } = middleOf(rowsIn(screen)[0])
  const down = (share) => screen.area.y + screen.area.height * share
  const points = [
    { x, y: down(LOW) },
    { x, y: down(HIGH), rests: TO_STAND },
  ]
  await phone.move([{ speed: SCROLL_SPEED, points }])
}
