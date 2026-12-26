import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Separator } from '@/components/ui/decoration/separator'

describe('Separator', () => {
  it.each([
    [undefined, 'horizontal'],
    ['vertical', 'vertical'],
  ] as const)('orientation %s renders as %s', (orientation, expected) => {
    const { getByRole } = render(<Separator orientation={orientation} />)

    expect(getByRole('separator')).toHaveAttribute(
      'aria-orientation',
      expected === 'horizontal' ? 'horizontal' : 'vertical',
    )
  })
})
