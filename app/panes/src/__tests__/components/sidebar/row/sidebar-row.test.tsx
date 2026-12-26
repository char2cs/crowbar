import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { SidebarRow } from '@/components/sidebar/row/sidebar-row'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/sidebar-row'

const baseRow: SidebarRowType = {
  id: 'row-1',
  kind: 'chat',
  parentId: null,
  order: 0,
  label: 'Fix the thing',
  workspaceId: null,
  working: false,
  hasView: false,
}

describe('SidebarRow', () => {
  it('renders the label as a tab', () => {
    render(<SidebarRow row={baseRow} onOpen={vi.fn()} tab="tab" />)
    expect(screen.getByRole('tab', { name: 'Fix the thing' })).toBeInTheDocument()
  })

  it.each([
    ['a row with a view', { hasView: true }, false],
    ['a row without a view', { hasView: false }, true],
  ])('marks %s selected only when it has no view', (_, over, selected) => {
    render(<SidebarRow row={{ ...baseRow, ...over }} onOpen={vi.fn()} tab="tab" />)
    expect(screen.getByRole('tab')).toHaveAttribute('aria-selected', String(selected))
  })

  it.each([
    ['click', (el: HTMLElement) => fireEvent.click(el)],
    ['Enter', (el: HTMLElement) => fireEvent.keyDown(el, { key: 'Enter' })],
    ['Space', (el: HTMLElement) => fireEvent.keyDown(el, { key: ' ' })],
  ])('opens the row on %s', (_, act) => {
    const onOpen = vi.fn()
    render(<SidebarRow row={baseRow} onOpen={onOpen} tab="tab" />)
    act(screen.getByRole('tab'))
    expect(onOpen).toHaveBeenCalledExactlyOnceWith('row-1')
  })

  it('draws a tab member without a glyph unless it is working', () => {
    const { container, rerender } = render(
      <SidebarRow row={baseRow} onOpen={vi.fn()} tab="tab-member" />,
    )
    expect(container.querySelector('svg')).toBeNull()
    rerender(<SidebarRow row={{ ...baseRow, working: true }} onOpen={vi.fn()} tab="tab-member" />)
    expect(container.querySelector('svg, [class*="spinner"]')).not.toBeNull()
  })

  it('forwards the drag pointer-down', () => {
    const onPointerDownDrag = vi.fn()
    render(
      <SidebarRow row={baseRow} onOpen={vi.fn()} tab="tab" onPointerDownDrag={onPointerDownDrag} />,
    )
    fireEvent.pointerDown(screen.getByRole('tab'))
    expect(onPointerDownDrag).toHaveBeenCalledOnce()
  })

  const branch: SidebarRowType = {
    ...baseRow,
    label: 'Fix pricing',
    subtitle: [
      { text: 'fix/pricing', tone: 'muted', mono: true },
      { text: '+12', tone: 'positive', mono: true },
      { text: '-3', tone: 'negative', mono: true },
    ],
  }

  it('draws the subtitle as a second line under the label', () => {
    render(<SidebarRow row={branch} onOpen={vi.fn()} />)
    const line = screen.getByText('fix/pricing').parentElement!
    expect(line.textContent).toBe('fix/pricing +12 -3')
    expect(screen.getByText('Fix pricing')).toBeInTheDocument()
  })

  it('draws the lead badge as the glyph of a locked row, on one line', () => {
    const badges = [{ icon: 'lock-fill', tone: 'neutral' as const, lead: true }]
    render(<SidebarRow row={{ ...branch, badges }} onOpen={vi.fn()} />)
    expect(screen.getByTestId('row-glyph-lock-fill')).toBeInTheDocument()
    expect(screen.queryByText('fix/pricing')).not.toBeInTheDocument()
  })

  it('leaves the line out when it only repeats the label', () => {
    render(<SidebarRow row={{ ...branch, label: 'fix/pricing' }} onOpen={vi.fn()} />)
    expect(screen.queryByText('+12')).not.toBeInTheDocument()
  })

  it('draws neither line nor lock without decorations', () => {
    render(<SidebarRow row={baseRow} onOpen={vi.fn()} />)
    expect(screen.getByRole('button').textContent).toBe('Fix the thing')
    expect(screen.queryByTestId('row-glyph-lock-fill')).not.toBeInTheDocument()
  })

  it('draws another badge at the end of the row, named by its tooltip', () => {
    const badges = [{ icon: 'warning', tooltip: 'ignored', tone: 'negative' as const, lead: false }]
    render(<SidebarRow row={{ ...baseRow, badges }} onOpen={vi.fn()} />)
    expect(screen.getByRole('img', { name: 'ignored' })).toBeInTheDocument()
  })

  it.each([
    ['an image', { kind: 'image' as const, value: 'data:image/png;base64,iVBORw==' }],
    ['an emoji', { kind: 'emoji' as const, value: '🚀' }],
    ['an icon name', { kind: 'icon' as const, value: 'star' }],
  ])('draws the folder’s style icon given as %s', (_, mark) => {
    const { container } = render(<SidebarRow row={{ ...baseRow, mark }} onOpen={vi.fn()} />)
    const drawn = {
      image: () => container.querySelector(`img[src="${mark.value}"]`),
      emoji: () => screen.queryByText(mark.value),
      icon: () => screen.queryByTestId(`row-glyph-${mark.value}`),
    }
    expect(drawn[mark.kind]()).not.toBeNull()
  })

  it('shows why a failed folder failed', () => {
    const row = { ...baseRow, kind: 'folder' as const, failure: 'no disk' }
    render(<SidebarRow row={row} onOpen={vi.fn()} />)
    expect(screen.getByText('no disk')).toBeInTheDocument()
  })

  it.each([
    ['on one line', {}],
    ['above a second line', { subtitle: branch.subtitle }],
  ])('lets a long name %s take its own direction', (_, over) => {
    const label = 'שלום לכולם וברוכים הבאים'
    render(<SidebarRow row={{ ...baseRow, ...over, label }} onOpen={vi.fn()} />)
    expect(screen.getByText(label)).toHaveAttribute('dir', 'auto')
  })
})
