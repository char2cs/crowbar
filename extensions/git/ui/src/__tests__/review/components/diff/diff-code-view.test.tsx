import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DiffCodeView } from '@/review/components/diff/diff-code-view'

interface CodeViewProps {
  options: { themeType: string; diffStyle: string }
}

const mounts = vi.hoisted(() => ({ count: 0 }))

vi.mock('@pierre/diffs/react', async () => {
  const { createElement } = await import('react')
  const countMount = (node: HTMLElement | null) => {
    if (node) mounts.count++
  }
  const CodeView = (props: CodeViewProps) =>
    createElement(
      'div',
      { 'data-testid': 'code-view', ref: countMount },
      `${props.options.themeType} ${props.options.diffStyle}`,
    )
  return { CodeView }
})

afterEach(() => {
  mounts.count = 0
  document.documentElement.style.removeProperty('--theme-type')
})

describe('DiffCodeView', () => {
  it.each([
    { published: 'dark', shown: 'dark split' },
    { published: '', shown: 'light split' },
  ])('hands the host theme ($published) to the viewer options', ({ published, shown }) => {
    if (published) document.documentElement.style.setProperty('--theme-type', published)

    render(<DiffCodeView initialItems={[]} options={{ diffStyle: 'split' }} />)

    expect(screen.getByTestId('code-view').textContent).toBe(shown)
  })

  it('starts a new viewer when its key changes', () => {
    const { rerender } = render(
      <DiffCodeView viewKey="a" initialItems={[]} options={{ diffStyle: 'split' }} />,
    )

    rerender(<DiffCodeView viewKey="a" initialItems={[]} options={{ diffStyle: 'split' }} />)
    rerender(<DiffCodeView viewKey="b" initialItems={[]} options={{ diffStyle: 'split' }} />)

    expect(mounts.count).toBe(2)
  })
})
