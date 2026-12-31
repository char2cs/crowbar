import { STILL } from '../driver/phone.mjs'
import { button, field, id } from '../driver/target.mjs'

const START = button('Start thread')

export async function startThread(phone, text) {
  const paper = field('New thread')
  await phone.tap(id('new-thread'))
  await phone.see(paper)
  await phone.tap(paper, STILL)
  await phone.see({ role: 'keyboard' })
  await phone.type(text, STILL)
  await phone.see({ ...paper, value: text })
  await phone.tap(START, STILL)
  await phone.seeGone(paper)
}
