import { assert } from '../../lib/wait.mjs'
import { fits } from '../driver/fits.mjs'
import { middleOf } from '../driver/phone.mjs'
import { button } from '../driver/target.mjs'

const ALERT = { role: 'alert' }

export function placeInAlert({ area, parts }, label) {
  const alert = parts.find((part) => fits(ALERT, part))
  if (!alert) return -1
  const shown = parts.filter((part) => fits(button(label), part) && holds(area, part))
  return shown.findIndex((part) => holds(alert.area, part))
}

export async function answer(phone, title, label) {
  const alert = { ...ALERT, label: title }
  await phone.see(alert)
  const place = placeInAlert(await phone.list(), label)
  assert(place >= 0, `“${title}” has the button “${label}”`)
  await phone.tap({ ...button(label), place })
  await phone.seeGone(alert)
}

function holds(area, part) {
  const { x, y } = middleOf(part)
  const isBeside = x >= area.x && x <= area.x + area.width
  return isBeside && y >= area.y && y <= area.y + area.height
}
