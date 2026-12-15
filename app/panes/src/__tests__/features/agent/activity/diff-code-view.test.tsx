import { render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

const seen = vi.hoisted(() => ({ options: [] as unknown[] }))
vi.mock('@pierre/diffs/react', () => ({
  CodeView: ({ options }: { options: unknown }) => {
    seen.options.push(options)
    return <div data-testid="code-view" />
  },
}))

import { DiffCodeView } from '@/features/agent/activity/diff-code-view'

afterEach(() => {
  document.documentElement.classList.remove('dark')
  seen.options.length = 0
})

describe('DiffCodeView', () => {
  it.each([
    { dark: false, themeType: 'light' },
    { dark: true, themeType: 'dark' },
  ])('passes themeType $themeType to the code view when dark is $dark', ({ dark, themeType }) => {
    document.documentElement.classList.toggle('dark', dark)
    render(<DiffCodeView items={[]} options={{ diffStyle: 'unified' }} />)
    expect(seen.options.at(-1)).toMatchObject({ diffStyle: 'unified', themeType })
  })

  it('wraps the view in a selectable container', () => {
    const { container } = render(<DiffCodeView items={[]} />)
    expect(container.querySelector('[data-selectable]')).toBeTruthy()
  })
})
