import { useRef, useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import { Dropdown } from '@/components/ui/dropdown/dropdown'

function Harness() {
  const anchorRef = useRef<HTMLButtonElement>(null)
  const [open, setOpen] = useState(false)
  return (
    <>
      <button ref={anchorRef} type="button" onClick={() => setOpen(true)}>
        Open
      </button>
      <Dropdown isOpen={open} onClose={() => setOpen(false)} anchorRef={anchorRef} animated={false}>
        <button type="button">Inside</button>
      </Dropdown>
    </>
  )
}

describe('Dropdown', () => {
  it('Esc closes it and hands focus back to its trigger', async () => {
    const user = userEvent.setup()
    render(<Harness />)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    screen.getByRole('button', { name: 'Inside' }).focus()

    await user.keyboard('{Escape}')

    expect(screen.queryByRole('button', { name: 'Inside' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Open' })).toHaveFocus()
  })
})

describe('Dropdown where the shell draws menus', () => {
  const copy = vi.fn()

  function open() {
    const shell = enterSheetShell('menu')
    const onClose = vi.fn()
    const items = [{ id: 'copy', label: 'Copy', onClick: copy }]
    render(<Dropdown isOpen onClose={onClose} point={{ x: 4, y: 8 }} items={items} />)
    return { shell, onClose }
  }

  afterEach(() => {
    leaveSheetShell()
    copy.mockClear()
  })

  it('asks for the menu at its place and draws none itself', () => {
    const { shell } = open()
    expect(screen.queryByRole('menu')).toBeNull()
    expect(shell.wishOf('menu')).toMatchObject({
      anchor: { x: 4, y: 8 },
      groups: [{ entries: [{ id: 'copy', title: 'Copy' }] }],
    })
  })

  it.each<{ answer: WishAnswer; runs: number }>([
    { answer: { kind: 'pickEntry', entry: 'copy' }, runs: 1 },
    { answer: { kind: 'closed' }, runs: 0 },
  ])('closes on $answer.kind', async ({ answer, runs }) => {
    const { shell, onClose } = open()

    await shell.answer(answer)

    expect(copy).toHaveBeenCalledTimes(runs)
    expect(onClose).toHaveBeenCalledOnce()
  })
})
