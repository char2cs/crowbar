import { STILL } from '../driver/phone.mjs'
import { row } from '../driver/target.mjs'

export async function openThread(phone, title) {
  await phone.tap(row(title), STILL)
  await phone.see({ id: 'title-thread', label: title })
}
