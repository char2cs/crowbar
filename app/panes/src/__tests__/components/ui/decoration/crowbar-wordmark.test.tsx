import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { CrowbarWordmark } from '@/components/ui/decoration/crowbar-wordmark'

describe('CrowbarWordmark', () => {
  it.each([['wordmark-a'], ['wordmark-b']])('renders an svg and forwards props (%s)', (id) => {
    const { getByTestId } = render(<CrowbarWordmark data-testid={id} />)

    expect(getByTestId(id).tagName.toLowerCase()).toBe('svg')
  })
})
