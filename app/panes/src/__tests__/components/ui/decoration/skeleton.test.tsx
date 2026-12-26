import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Skeleton } from '@/components/ui/decoration/skeleton'

describe('Skeleton', () => {
  it.each([['a'], ['b']])('forwards props to the placeholder (%s)', (id) => {
    const { getByTestId } = render(<Skeleton data-testid={id} />)

    expect(getByTestId(id)).toHaveAttribute('data-slot', 'skeleton')
  })
})
