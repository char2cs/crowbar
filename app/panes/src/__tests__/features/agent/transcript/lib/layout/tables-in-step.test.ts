import type { UIEvent } from 'react'
import { beforeEach, describe, expect, it } from 'vitest'
import { joinTables, TablesInStep } from '@/features/agent/transcript/lib/layout/tables-in-step'

const row = (seam: string, prose: string) =>
  `<div data-row><article data-seam="${seam}"><div class="agent-prose">${prose}</div></article></div>`
const TABLE = '<table></table>'

beforeEach(() => {
  document.body.innerHTML = [
    row('below', `${TABLE}<p></p>${TABLE}`),
    row('both', TABLE),
    row('above', `${TABLE}<p></p>${TABLE}`),
  ].join('')
})

const tables = () => [...document.querySelectorAll('table')]
const places = () => tables().map((table) => table.scrollLeft)

function slide(step: TablesInStep, at: number, left: number) {
  const target = tables()[at]!
  target.scrollLeft = left
  step.follow({ target } as unknown as UIEvent)
}

describe('TablesInStep', () => {
  it.each([1, 2, 3])('moves every part of one table with part %i, and no other table', (at) => {
    slide(new TablesInStep(), at, 40)
    expect(places()).toEqual([0, 40, 40, 40, 0])
  })

  it('leaves the part that is being slid alone when the others report their move late', () => {
    const step = new TablesInStep()
    slide(step, 1, 40)
    tables()[1]!.scrollLeft = 60
    slide(step, 2, 40)
    expect(places()).toEqual([0, 60, 40, 40, 0])
    slide(step, 2, 10)
    expect(places()).toEqual([0, 10, 10, 10, 0])
  })
})

describe('joinTables', () => {
  it('puts a part that comes into view where the others stand', () => {
    tables()[1]!.scrollLeft = 40
    joinTables(document.querySelectorAll<HTMLElement>('article')[2]!)
    expect(places()).toEqual([0, 40, 0, 40, 0])
  })
})
