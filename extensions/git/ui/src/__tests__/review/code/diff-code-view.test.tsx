import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DiffCodeView } from '@/review/code/diff-code-view'

interface CodeViewProps {
  options: { themeType: string; diffStyle: string }
}

vi.mock('@pierre/diffs/react', async () => {
  const { createElement } = await import('react')
  const CodeView = (props: CodeViewProps) =>
    createElement(
      'div',
      { 'data-testid': 'code-view' },
      `${props.options.themeType} ${props.options.diffStyle}`,
    )
  return { CodeView }
})

afterEach(() => {
  document.documentElement.style.removeProperty('--theme-type')
})

describe('DiffCodeView', () => {
  it.each([
    { published: 'dark', shown: 'dark split' },
    { published: '', shown: 'light split' },
  ])('hands the host theme ($published) to the viewer options', ({ published, shown }) => {
    if (published) document.documentElement.style.setProperty('--theme-type', published)

    render(<DiffCodeView options={{ diffStyle: 'split' }} />)

    expect(screen.getByTestId('code-view').textContent).toBe(shown)
  })
})
