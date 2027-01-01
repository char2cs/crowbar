import { expect, test } from 'bun:test'
import { everyTab } from './tabs.mjs'

const IN_VIEW = 3

function stripOf(count, chosen) {
  const names = Array.from({ length: count }, (_, at) => `tab p${at}`)
  let shown = chosen
  return {
    names,
    list: async () => {
      const start = Math.max(0, Math.min(shown - 1, count - IN_VIEW))
      const view = names.slice(start, start + IN_VIEW)
      const parts = view.map((id) => ({ id, states: id === names[shown] ? ['selected'] : [] }))
      return { parts: [...parts, { id: 'tab new', states: [] }] }
    },
    tap: async ({ id }) => {
      shown = names.indexOf(id)
    },
    see: async () => {},
  }
}

test.each([
  ['the last is shown', 10, 9],
  ['the first is shown', 10, 0],
  ['one in the middle is shown', 10, 5],
  ['all are in view', 3, 1],
  ['there is one', 1, 0],
])('the strip is walked from end to end when %s', async (_, count, chosen) => {
  const strip = stripOf(count, chosen)
  expect((await everyTab(strip)).map((tab) => tab.id)).toEqual(strip.names)
})
