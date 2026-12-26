import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, createEvent, fireEvent, render } from '@testing-library/react'
import { SplitDropOverlay } from '@/features/panes/components/split/split-drop-overlay'

const RECT = { left: 0, top: 0, width: 400, height: 300, right: 400, bottom: 300, x: 0, y: 0 }

afterEach(cleanup)

function overlay(visible = true, activeZoneOverride?: 'left') {
  const onDrop = vi.fn()
  const view = render(
    <SplitDropOverlay visible={visible} onDrop={onDrop} activeZoneOverride={activeZoneOverride} />,
  )
  const node = view.container.querySelector('[data-split-drop-overlay]') as HTMLElement | null
  if (node) node.getBoundingClientRect = () => RECT as DOMRect
  return { node, onDrop, container: view.container }
}

function dragEventAt(
  type: 'dragOver' | 'drop' | 'dragLeave',
  node: HTMLElement,
  init: { clientX?: number; clientY?: number; relatedTarget?: EventTarget | null },
) {
  const event = createEvent[type](node, { dataTransfer: { dropEffect: 'none' } })
  Object.defineProperties(event, {
    clientX: { value: init.clientX ?? 0 },
    clientY: { value: init.clientY ?? 0 },
    relatedTarget: { value: init.relatedTarget ?? null },
  })
  fireEvent(node, event)
}

const NOT_AN_EDGE = { clientX: 200, clientY: 150 }

describe('SplitDropOverlay', () => {
  it('renders nothing while no drag is in flight', () => {
    expect(overlay(false).node).toBeNull()
  })

  it.each([
    ['the left edge', { clientX: 10, clientY: 150 }, 'left'],
    ['the right edge', { clientX: 390, clientY: 150 }, 'right'],
    ['the top edge', { clientX: 200, clientY: 10 }, 'top'],
    ['the bottom edge', { clientX: 200, clientY: 290 }, 'bottom'],
    ['the middle', NOT_AN_EDGE, 'center'],
  ])('drops on %s into the %s zone', (_, point, zone) => {
    const { node, onDrop } = overlay()
    dragEventAt('drop', node!, point)
    expect(onDrop).toHaveBeenCalledWith(zone, expect.anything())
  })

  it('highlights the zone under a dragged tab and clears it when the drag leaves', () => {
    const { node, container } = overlay()
    dragEventAt('dragOver', node!, { clientX: 10, clientY: 150 })
    expect(container.querySelectorAll('[data-split-drop-overlay] > div')).toHaveLength(1)

    dragEventAt('dragLeave', node!, { relatedTarget: document.body })

    expect(container.querySelectorAll('[data-split-drop-overlay] > div')).toHaveLength(0)
  })

  it('shows the zone it is told to, ignoring the pointer', () => {
    const { container } = overlay(true, 'left')
    expect(container.querySelectorAll('[data-split-drop-overlay] > div')).toHaveLength(1)
  })
})
