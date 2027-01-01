import { id } from '../driver/target.mjs'

const NEW_TAB = 'tab new'
const LAST = -1
const FIRST = 0
const isChosen = (tab) => tab.states.includes('selected')

export async function tabsOn(phone) {
  const { parts } = await phone.list()
  return parts.filter((part) => part.id.startsWith('tab ') && part.id !== NEW_TAB)
}

export async function everyTab(phone) {
  return walkTo(phone, FIRST, await walkTo(phone, LAST, []))
}

async function walkTo(phone, end, known) {
  const seen = await tabsOn(phone)
  const all = joined(known, seen, end)
  const next = seen.at(end)
  if (!next || isChosen(next)) return all
  await phone.tap(id(next.id))
  await phone.see({ id: next.id, state: 'selected' })
  return walkTo(phone, end, all)
}

function joined(known, seen, end) {
  const fresh = seen.filter((tab) => !known.some((one) => one.id === tab.id))
  return end === FIRST ? [...fresh, ...known] : [...known, ...fresh]
}
