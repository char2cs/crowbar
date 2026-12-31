import { button, id } from '../driver/target.mjs'

export const FIELD = id('search')

export async function searchFor(phone, text) {
  await phone.pull('down')
  await phone.see(FIELD)
  await phone.see(button('Cancel'))
  await phone.type(text)
  await phone.see({ ...FIELD, value: text })
}
