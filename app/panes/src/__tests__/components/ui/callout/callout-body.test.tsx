import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { CalloutBody, calloutClassName } from '@/components/ui/callout/callout-body'

describe('CalloutBody', () => {
  it.each([
    [undefined, '💡'],
    ['', '💡'],
    ['🔥', '🔥'],
  ])('shows the icon %j as %s', (icon, shown) => {
    const { getByText } = render(<CalloutBody icon={icon}>content</CalloutBody>)

    expect(getByText(shown)).toBeInTheDocument()
    expect(getByText('content')).toBeInTheDocument()
  })

  it('prefers a custom icon slot over the emoji', () => {
    const { getByText, queryByText } = render(
      <CalloutBody icon="🔥" iconSlot={<b>custom</b>}>
        content
      </CalloutBody>,
    )

    expect(getByText('custom')).toBeInTheDocument()
    expect(queryByText('🔥')).toBeNull()
  })
})

describe('calloutClassName', () => {
  it.each([undefined, 'extra'])('keeps the caller class %j', (className) => {
    const result = calloutClassName(className)

    expect(className ? result.includes(className) : result.length > 0).toBe(true)
  })
})
