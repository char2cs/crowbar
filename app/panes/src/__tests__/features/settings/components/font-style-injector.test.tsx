import { act, render } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { FontStyleInjector } from '@/features/settings/components/font-style-injector'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const rootVar = (name: string) => document.documentElement.style.getPropertyValue(name)

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('FontStyleInjector', () => {
  it.each([
    ['--editor-font-family', 'fontFamily', 'Berkeley Mono', '"Berkeley Mono", '],
    ['--app-font-family', 'uiFontFamily', 'Inter', '"Inter", '],
    ['--app-heading-font-family', 'headingFontFamily', 'Georgia, serif', 'Georgia, serif, '],
  ] as const)('sets %s from %s', (variable, key, value, prefix) => {
    act(() =>
      useSettingsStore.setState({
        settings: { ...getDefaultSettingsSnapshot(), [key]: value },
      }),
    )

    render(<FontStyleInjector />)

    expect(rootVar(variable).startsWith(prefix)).toBe(true)
  })

  it('publishes the UI size, scale and markdown size', () => {
    act(() =>
      useSettingsStore.setState({
        settings: { ...getDefaultSettingsSnapshot(), uiFontSize: 16, markdownFontSize: 18 },
      }),
    )

    render(<FontStyleInjector />)

    expect(rootVar('--app-ui-font-size')).toBe('16px')
    expect(rootVar('--md-base-font-size')).toBe('18px')
    expect(Number(rootVar('--app-ui-scale'))).toBeGreaterThan(1)
  })

  it('tags the platform on the root', () => {
    render(<FontStyleInjector />)

    expect(document.documentElement.getAttribute('data-platform')).toBeTruthy()
  })
})
