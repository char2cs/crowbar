import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { CodeBlockLanguageLabel } from '@/components/ui/code-block/code-block-language-label'

describe('CodeBlockLanguageLabel', () => {
  it.each([
    ['go', 'Go'],
    ['typescript', 'TypeScript'],
  ])('labels %s as %s', (lang, label) => {
    const { getByText } = render(<CodeBlockLanguageLabel lang={lang} />)

    expect(getByText(label)).toBeInTheDocument()
  })

  it.each([[undefined], [null], ['']])('draws nothing for %j', (lang) => {
    const { container } = render(<CodeBlockLanguageLabel lang={lang} />)

    expect(container).toBeEmptyDOMElement()
  })
})
