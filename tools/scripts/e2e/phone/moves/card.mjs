import { assertEqual, until } from '../../lib/wait.mjs'
import { middleOf } from '../driver/phone.mjs'
import { button, field, id } from '../driver/target.mjs'

export const CARD = id('running')
export const NEW_THREAD = id('new-thread')
export const RAISE = button('Show every working thread')
export const LOWER = button('Show less')
export const SEARCH = field('Search working threads')
export const WAITING = 'Waiting for you'
export const WORKING = 'Working'
const UNNAMED = { id: '', role: 'button' }
const CONTROLS = [RAISE.label, LOWER.label]
const PULL_SPEED = 450
const HIGH = 0.3

export const running = (title) => ({ ...UNNAMED, label: title })
export const runningAs = (title, value) => ({ ...running(title), value })

const cardOn = ({ parts }) => parts.find((part) => part.id === CARD.id)

export function isAboveTheCard(screen, part) {
  const { area } = screen
  const end = cardOn(screen)?.area.y ?? area.y + area.height
  return part.area.y + part.area.height < end
}

export function partsOnTheCard(screen) {
  const card = cardOn(screen)
  const isRow = (part) =>
    part.id === UNNAMED.id && part.role === UNNAMED.role && !CONTROLS.includes(part.label)
  const isOnIt = ({ area }) => area.height > 0 && area.y >= card.area.y
  const rows = card ? screen.parts.filter((part) => isRow(part) && isOnIt(part)) : []
  return rows.toSorted((one, other) => one.area.y - other.area.y)
}

export const rowsOnTheCard = (screen) =>
  partsOnTheCard(screen).map(({ label, value }) => [label, value].filter(Boolean).join(': '))

export async function cardHas(phone, wanted) {
  phone.step(`the card has ${JSON.stringify(wanted)}`)
  await until('the card to have its rows', async () => {
    assertEqual(rowsOnTheCard(await phone.list()), wanted, 'the rows of the closed card')
    return true
  })
}

export async function raiseByTheChevron(phone) {
  await phone.tap(RAISE)
  await phone.see(LOWER)
  await phone.see(SEARCH)
}

export async function raiseByHand(phone) {
  const { area } = await phone.list()
  const from = middleOf(await phone.read(CARD))
  const points = [from, { x: from.x, y: area.y + area.height * HIGH }]
  await phone.move([{ speed: PULL_SPEED, points }])
  await phone.see(LOWER)
  await phone.see(SEARCH)
}

export async function lower(phone) {
  await phone.tap(LOWER)
  await phone.see(RAISE)
  await phone.see(NEW_THREAD)
  await phone.seeGone(SEARCH)
}

export async function swipeOnTheCard(phone, way) {
  const { area } = await phone.list()
  const { y } = middleOf(await phone.read(CARD))
  await phone.slide(way, { at: (y - area.y) / area.height })
}
