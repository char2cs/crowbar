import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Badge } from '@/components/ui/badge/badge'

describe('Badge', () => {
  it.each([['default'], ['secondary'], ['outline']] as const)(
    'renders its children in a span for variant %s',
    (variant) => {
      const { getByText } = render(<Badge variant={variant}>label</Badge>)
      const badge = getByText('label')

      expect(badge.tagName).toBe('SPAN')
      expect(badge).toHaveAttribute('data-slot', 'badge')
    },
  )

  it('renders through a custom element when asked to', () => {
    const { getByRole } = render(<Badge render={<a href="/x" />}>link</Badge>)

    expect(getByRole('link', { name: 'link' })).toHaveAttribute('data-slot', 'badge')
  })
})
