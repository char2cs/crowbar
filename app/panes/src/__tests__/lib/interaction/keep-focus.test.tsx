import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { keepFocus } from '@/lib/interaction/keep-focus'

it('a press on the button runs it and leaves the focus in the field', async () => {
  const onClick = vi.fn()
  render(
    <>
      <input aria-label="field" />
      <button onMouseDown={keepFocus} onClick={onClick}>
        act
      </button>
    </>,
  )
  const field = screen.getByLabelText('field')
  field.focus()

  await userEvent.click(screen.getByRole('button', { name: 'act' }))

  expect(onClick).toHaveBeenCalledOnce()
  expect(field).toHaveFocus()
})
