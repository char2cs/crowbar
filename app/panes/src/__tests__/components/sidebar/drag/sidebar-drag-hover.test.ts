import { act } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  followDropLine,
  samePaneHit,
  settleDropLine,
} from '@/components/sidebar/drag/sidebar-drag-hover'
import type { SidebarPaneHit } from '@/components/sidebar/pane-hit/sidebar-pane-hit'
import { useDragStore } from '@/features/panes/stores/drag-store'
import {
  ROW_H,
  PANE_HIT_ATTR,
  baseRow,
  makePane,
  makeRow,
  move,
  paneBox,
  press,
  release,
  renderDrag,
  setUpDragHarness,
} from '@/__tests__/components/sidebar/test-support/drag-harness'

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

describe('hovering a pane during a drag', () => {
  setUpDragHarness()

  describe('the pane-hit indicator (spec §8.2)', () => {
    it('marks the hovered pane with PANE_HIT_ATTR, and only that pane', () => {
      const rowA = makeRow(baseRow, 0)
      const pane1 = makePane('pane-1', paneBox(300))
      const pane2 = makePane('pane-2', paneBox(600))
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)

      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(true)
      expect(pane2.hasAttribute(PANE_HIT_ATTR)).toBe(false)
    })

    it('moves the mark when the drag crosses from one pane to another', () => {
      const rowA = makeRow(baseRow, 0)
      const pane1 = makePane('pane-1', paneBox(300))
      const pane2 = makePane('pane-2', paneBox(600))
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(true)

      move(700, 200)
      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(false)
      expect(pane2.hasAttribute(PANE_HIT_ATTR)).toBe(true)
    })

    it('does not repaint on a zone change within the SAME pane (center → edge)', () => {
      const rowA = makeRow(baseRow, 0)
      const pane1 = makePane('pane-1', paneBox(300))
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(true)

      move(310, 200)
      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(true)
    })

    it('clears the mark once the pointer leaves every pane', () => {
      const rowA = makeRow(baseRow, 0)
      const pane1 = makePane('pane-1', paneBox(300))
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(true)

      move(10, ROW_H + 2)
      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(false)
    })

    it('clears the mark on release', () => {
      const rowA = makeRow(baseRow, 0)
      const pane1 = makePane('pane-1', paneBox(300))
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      release(400, 200)

      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(false)
    })

    it('clears the mark on pointercancel', () => {
      const rowA = makeRow(baseRow, 0)
      const pane1 = makePane('pane-1', paneBox(300))
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      act(() => {
        window.dispatchEvent(new Event('pointercancel', { bubbles: true }))
      })

      expect(pane1.hasAttribute(PANE_HIT_ATTR)).toBe(false)
    })

    it('marks the element the pointer is actually over — not the first same-paneId node in the document', () => {
      const rowA = makeRow(baseRow, 0)
      const hiddenOtherWorkspacePane = makePane('root-pane', {
        top: 0,
        bottom: 0,
        left: 0,
        right: 0,
        width: 0,
        height: 0,
      })
      const visiblePane = makePane('root-pane', paneBox(300))
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)

      expect(visiblePane.hasAttribute(PANE_HIT_ATTR)).toBe(true)
      expect(hiddenOtherWorkspacePane.hasAttribute(PANE_HIT_ATTR)).toBe(false)
    })
  })

  describe('the split preview a pane hover publishes (spec §8.1)', () => {
    const pane1Rect = {
      top: 100,
      bottom: 300,
      left: 300,
      right: 500,
      width: 200,
      height: 200,
    }

    it('names the pane AND the zone a release would land in', () => {
      const rowA = makeRow(baseRow, 0)
      makePane('pane-1', pane1Rect)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)

      expect(useDragStore.getState().hover).toEqual({ paneId: 'pane-1', zone: 'center' })
    })

    it('follows the pointer from the middle out to an edge, within one pane', () => {
      const rowA = makeRow(baseRow, 0)
      makePane('pane-1', pane1Rect)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      move(480, 200)

      expect(useDragStore.getState().hover).toEqual({ paneId: 'pane-1', zone: 'right' })

      move(400, 120)
      expect(useDragStore.getState().hover).toEqual({ paneId: 'pane-1', zone: 'top' })
    })

    it('clears once the pointer leaves every pane', () => {
      const rowA = makeRow(baseRow, 0)
      makePane('pane-1', pane1Rect)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      move(10, ROW_H + 2)

      expect(useDragStore.getState().hover).toEqual({ paneId: null, zone: null })
    })

    it('clears on release, so the preview never outlives the drag that drew it', () => {
      const rowA = makeRow(baseRow, 0)
      makePane('pane-1', pane1Rect)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(400, 200)
      release(400, 200)

      expect(useDragStore.getState().hover).toEqual({ paneId: null, zone: null })
    })
  })
})
