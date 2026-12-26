import { describe, expect, it } from 'vitest'
import { cloneGhostRows, cloneGhostTab } from '@/components/layout/drag-ghost/drag-ghost'

function row(text = 'a row'): HTMLElement {
  const el = document.createElement('div')
  el.id = 'source'
  el.className = 'text-foreground'
  el.textContent = text
  return el
}

describe('lifted drag ghost', () => {
  it.each([
    ['row', (el: HTMLElement) => cloneGhostRows([el], 1)],
    ['view tab', (el: HTMLElement) => cloneGhostTab(el)],
  ])('clones a %s onto the control surface without touching the source', (_kind, clone) => {
    const el = row()
    const before = el.outerHTML
    const { nodes } = clone(el)
    expect(nodes[0]).not.toBe(el)
    expect(nodes[0].textContent).toBe('a row')
    expect(nodes[0].classList.contains('control-surface')).toBe(true)
    expect(nodes[0].hasAttribute('id')).toBe(false)
    expect(el.outerHTML).toBe(before)
  })

  it('removes inverted-text children from the clone only', () => {
    const el = row()
    const glyph = document.createElement('span')
    glyph.className = 'size-4 text-foreground-inverse'
    el.appendChild(glyph)
    const { nodes } = cloneGhostRows([el], 1)
    expect(nodes[0].querySelector('[class*="foreground-inverse"]')).toBeNull()
    expect(glyph.className).toContain('foreground-inverse')
  })

  it('stacks at most three rows and keeps the total count', () => {
    const rows = [row('1'), row('2'), row('3'), row('4')]
    const ghost = cloneGhostRows(rows, 4)
    expect(ghost.nodes).toHaveLength(3)
    expect(ghost.count).toBe(4)
    expect(ghost.nodes[0].style.opacity).toBe('1')
    expect(ghost.nodes[1].style.opacity).not.toBe('1')
  })

  it('drops test ids from a cloned view tab', () => {
    const tab = row()
    tab.setAttribute('data-testid', 'tab')
    const { nodes } = cloneGhostTab(tab)
    expect(nodes[0].hasAttribute('data-testid')).toBe(false)
  })
})
