import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Spinner } from '@/components/ui/spinner/spinner'

describe('Spinner', () => {
  it.each([['sm'], ['lg']])('announces loading status (%s)', (cls) => {
    const { getByRole } = render(<Spinner className={cls} />)

    expect(getByRole('status', { name: 'Loading' })).toBeInTheDocument()
  })

  it('paints in the color of the words around it, whatever class its caller gives it', () => {
    const { getByRole } = render(
      <p style={{ color: 'rgb(1, 2, 3)' }}>
        <Spinner className="text-primary" /> Saving
      </p>,
    )
    expect(getComputedStyle(getByRole('status')).color).toBe('rgb(1, 2, 3)')
  })
})
