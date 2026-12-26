import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Keybinding from '@/components/ui/decoration/keybinding'

describe('Keybinding', () => {
  it.each([[{ keys: [] }], [{}]])('renders nothing for %j', (props) => {
    const { container } = render(<Keybinding {...props} />)

    expect(container).toBeEmptyDOMElement()
  })

  it.each([['A'], ['Z']])('renders the key %s in a kbd element', (key) => {
    const { getByText } = render(<Keybinding keys={[key]} />)

    expect(getByText(key).tagName).toBe('KBD')
  })
})
