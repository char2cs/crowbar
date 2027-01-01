import { middleOf } from '../driver/phone.mjs'

const UNTIL_THE_MENU_IS_OPEN = 1.5
const CARRY_SPEED = 120
export const A_MOMENT = 0.3
export const ASIDE = 60

export const carrying = (from, ...stops) => ({
  speed: CARRY_SPEED,
  points: [{ ...from, lies: UNTIL_THE_MENU_IS_OPEN }, ...stops],
})

export const carry = (phone, target, place) => phone.carry(target, { ...place, lies: A_MOMENT })

export async function carryOutOfTheMenu(phone, target, place) {
  const from = middleOf(await phone.read(target))
  const beside = { x: from.x + ASIDE, y: from.y }
  await phone.move([carrying(from, beside, { ...place, lies: A_MOMENT })])
}

export async function slideInTheMenu(phone, target, { y }) {
  const from = middleOf(await phone.read(target))
  await phone.move([carrying(from, { x: from.x, y, lies: A_MOMENT })])
}
