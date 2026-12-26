import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Card } from '@/components/ui/card/card'
import { CardContent } from '@/components/ui/card/card-content'
import { CardHeader } from '@/components/ui/card/card-header'
import { CardTitle } from '@/components/ui/card/card-title'

describe('card slots', () => {
  it.each([
    ['card', Card],
    ['card-header', CardHeader],
    ['card-title', CardTitle],
    ['card-panel', CardContent],
  ])('tags the %s part with its slot and keeps caller classes', (slot, Part) => {
    const { getByText } = render(<Part className="extra">body</Part>)
    const element = getByText('body')

    expect(element).toHaveAttribute('data-slot', slot)
    expect(element.classList.contains('extra')).toBe(true)
  })

  it('renders through a custom element when asked to', () => {
    const { getByRole } = render(<Card render={<section aria-label="panel" />} />)

    expect(getByRole('region', { name: 'panel' })).toHaveAttribute('data-slot', 'card')
  })
})
