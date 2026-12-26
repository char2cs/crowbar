import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ChoiceOptionKey } from '@/features/agent/composer/choice/option/choice-option-key'

describe('ChoiceOptionKey', () => {
  it.each([
    [0, '1'],
    [4, '5'],
    [8, '9'],
  ])('labels place %i with the key %s', (place, label) => {
    const { container } = render(<ChoiceOptionKey place={place} />)

    expect(container.querySelector('kbd')).toHaveTextContent(label)
  })

  it.each([9, 10, 42])('draws no key for place %i, which has no digit', (place) => {
    const { container } = render(<ChoiceOptionKey place={place} />)

    expect(container).toBeEmptyDOMElement()
  })
})
