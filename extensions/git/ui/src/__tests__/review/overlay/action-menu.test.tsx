import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ActionMenu } from '@/review/overlay/action-menu'

function renderMenu() {
  const onEdit = vi.fn()
  const onDelete = vi.fn()
  render(
    <main className="rv-root">
      <article>
        <ActionMenu
          label="Comment actions"
          icon={<span>...</span>}
          items={[
            { label: 'Edit', icon: null, onSelect: onEdit },
            { label: 'Delete', icon: null, onSelect: onDelete, destructive: true, separated: true },
          ]}
        />
      </article>
    </main>,
  )
  return { onEdit, onDelete }
}

describe('ActionMenu', () => {
  it('lists its items only while open', () => {
    renderMenu()
    expect(screen.queryByRole('menu')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Comment actions' }))

    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
      'Edit',
      'Delete',
    ])
  })

  it.each([
    {
      name: 'runs the selected item and closes',
      act: () => fireEvent.click(screen.getByRole('menuitem', { name: 'Edit' })),
      edits: 1,
    },
    {
      name: 'closes on Escape without running anything',
      act: () => fireEvent.keyDown(document, { key: 'Escape' }),
      edits: 0,
    },
  ])('$name', ({ act, edits }) => {
    const { onEdit, onDelete } = renderMenu()
    fireEvent.click(screen.getByRole('button', { name: 'Comment actions' }))

    act()

    expect(onEdit).toHaveBeenCalledTimes(edits)
    expect(onDelete).not.toHaveBeenCalled()
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it.each([
    { half: 'upper', top: 100, side: 'top' },
    { half: 'lower', top: 700, side: 'bottom' },
  ] as const)('opens clear of its card, on the free side of the $half half', ({ top, side }) => {
    renderMenu()
    const trigger = screen.getByRole('button', { name: 'Comment actions' })
    vi.spyOn(trigger, 'getBoundingClientRect').mockReturnValue(new DOMRect(500, top, 24, 24))

    fireEvent.click(trigger)

    const menu = screen.getByRole('menu')
    expect(screen.getByRole('article').contains(menu)).toBe(false)
    expect(screen.getByRole('main').contains(menu)).toBe(true)
    expect(menu.style[side]).not.toBe('')
  })
})
