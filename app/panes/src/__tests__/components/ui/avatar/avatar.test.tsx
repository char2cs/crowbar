import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Avatar } from '@/components/ui/avatar/avatar'

describe('Avatar', () => {
  it.each([['first'], ['second']])('forwards props to the root slot (%s)', (label) => {
    const { getByLabelText } = render(<Avatar aria-label={label} />)

    expect(getByLabelText(label)).toHaveAttribute('data-slot', 'avatar')
  })
})
