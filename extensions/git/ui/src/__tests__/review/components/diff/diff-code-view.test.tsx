import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DiffCodeView } from '@/review/components/diff/diff-code-view'

const mounts = vi.hoisted(() => ({ count: 0 }))

vi.mock('@pierre/diffs/react', async () => {
  const { createElement, useEffect } = await import('react')
  return {
    CodeView: (props: { options: { themeType: string; diffStyle: string } }) => {
      useEffect(() => {
        mounts.count++
      }, [])
      return createElement(
        'div',
        { 'data-testid': 'code-view' },
        `${props.options.themeType} ${props.options.diffStyle}`,
      )
    },
  }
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
