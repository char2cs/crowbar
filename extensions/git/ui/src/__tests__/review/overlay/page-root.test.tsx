import { render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { ConfirmDialog } from '@/review/overlay/confirm-dialog'
import { pageRoot } from '@/review/overlay/page-root'

function Page({ asks }: { asks: boolean }) {
  return (
    <main className="rv-root">
      <article>
        {asks && (
          <ConfirmDialog
            title="Delete?"
            description="For good."
            confirmLabel="Delete"
            onConfirm={vi.fn()}
            onCancel={vi.fn()}
          />
        )}
      </article>
    </main>
  )
}

it('hosts a question outside the card that asks it, where nothing clips it', () => {
  const { rerender } = render(<Page asks={false} />)
  rerender(<Page asks />)
  const dialog = screen.getByRole('alertdialog')

  expect(pageRoot()).toBe(screen.getByRole('main'))
  expect(pageRoot().contains(dialog)).toBe(true)
  expect(screen.getByRole('article').contains(dialog)).toBe(false)
})
