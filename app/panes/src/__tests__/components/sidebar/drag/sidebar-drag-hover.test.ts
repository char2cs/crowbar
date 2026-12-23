import { describe, expect, it } from 'vitest'
import {
  followDropLine,
  samePaneHit,
  settleDropLine,
} from '@/components/sidebar/drag/sidebar-drag-hover'
import type { SidebarPaneHit } from '@/components/sidebar/pane-hit/sidebar-pane-hit'

const hit = (paneId: string, zone: SidebarPaneHit['zone']): SidebarPaneHit => ({
  kind: 'pane',
  paneId,
  zone,
})

describe('samePaneHit', () => {
  it.each([
    [null, null, true],
    [null, hit('p1', 'left'), false],
    [hit('p1', 'left'), null, false],
    [hit('p1', 'left'), hit('p1', 'left'), true],
    [hit('p1', 'left'), hit('p1', 'right'), false],
    [hit('p1', 'left'), hit('p2', 'left'), false],
  ])('%j vs %j is %s', (a, b, same) => {
    expect(samePaneHit(a, b)).toBe(same)
  })
})

describe('drop line tracking', () => {
  it('follows the pointer without easing, then settles back to the stylesheet', () => {
    const el = document.createElement('div')
    followDropLine(el)
    expect(el.style.transition).toBe('none')
    settleDropLine(el)
    expect(el.style.transition).toBe('')
  })

  it.each([followDropLine, settleDropLine])('ignores a missing line', (change) => {
    expect(() => change(null)).not.toThrow()
  })
})
