import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Spinner } from '@/components/ui/spinner/spinner'

describe('Spinner', () => {
  it.each([['sm'], ['lg']])('announces loading status (%s)', (cls) => {
    const { getByRole } = render(<Spinner className={cls} />)

    expect(getByRole('status', { name: 'Loading' })).toBeInTheDocument()
  })
})
