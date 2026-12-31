import { middleOf } from '../driver/phone.mjs'

const UNTIL_LIFTED = 0.8
const CARRY_SPEED = 400

export async function carry(phone, target, ...stops) {
  const from = middleOf(await phone.read(target))
  return phone.move([carrying(from, ...stops)])
}

export const carrying = (from, ...stops) => ({
  speed: CARRY_SPEED,
  points: [{ ...from, rests: UNTIL_LIFTED }, ...stops],
})

export const topOf = ({ area }) => ({
  x: area.x + area.width / 2,
  y: area.y + 2,
})
