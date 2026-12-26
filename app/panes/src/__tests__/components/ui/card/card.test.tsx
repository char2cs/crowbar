import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Card as Part } from '@/components/ui/card/card'

describe('card', () => {
  it.each(['first', 'second'])('renders children %s in a div', (text) => {
    const { getByText } = render(<Part>{text}</Part>)

    expect(getByText(text).tagName).toBe('DIV')
  })
})
