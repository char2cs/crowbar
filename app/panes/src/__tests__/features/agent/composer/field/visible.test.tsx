import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Visible } from '@/features/agent/composer/field/visible'

describe('Visible', () => {
  it('draws plain text as it is', () => {
    const { container } = render(<Visible text="echo hi" />)

    expect(container).toHaveTextContent('echo hi')
    expect(container.querySelector('span')).toBeNull()
  })

  it.each([
    ['a bidi override', 'a‮b', '\\u{202E}'],
    ['a bell', 'a\u0007b', '\\u{7}'],
    ['a zero-width space', 'a​b', '\\u{200B}'],
  ])('writes %s out as an escape in place of the character', (_, text, escape) => {
    const { container } = render(<Visible text={text} />)

    expect(container).toHaveTextContent(`a${escape}b`)
    expect(screen.getByText(escape)).toBeInTheDocument()
  })
})
