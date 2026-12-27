import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { ReadProblem } from '@/changes/panel/read-problem'

it('says what could not be read and offers to try again', () => {
  const onRetry = vi.fn()
  render(<ReadProblem said="No files." onRetry={onRetry} />)

  fireEvent.click(screen.getByRole('button', { name: 'Try again' }))

  expect(screen.getByRole('alert').textContent).toContain('No files.')
  expect(onRetry).toHaveBeenCalledTimes(1)
})
