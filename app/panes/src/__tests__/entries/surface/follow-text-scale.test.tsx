import { render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { followTextScale } from '@/entries/surface/follow-text-scale'
import { FontStyleInjector } from '@/features/settings/components/font-style-injector'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useZoomStore } from '@/features/window/stores/viewport/zoom-store'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'

const root = document.documentElement

function shellThatSends(scale: string) {
  render(<FontStyleInjector />)
  followTextScale({
    onTheme: (listener) => (listener({ 'app-ui-scale': scale }), () => undefined),
  })
}

function sizes() {
  const written = ['--app-ui-scale', '--md-base-font-size', '--text-scale']
  return written.map((name) => root.style.getPropertyValue(name))
}

afterEach(() => {
  root.removeAttribute('style')
  root.removeAttribute('data-large-text')
  setDevice('computer')
  useZoomStore.getState().actions.resetZoom()
})

describe('followTextScale', () => {
  it.each([
    {
      device: 'phone' as const,
      written: ['calc(1 * var(--text-scale, 1))', 'calc(18px * var(--text-scale, 1))', '3'],
      editor: 3,
    },
    { device: 'computer' as const, written: ['1', '18px', ''], editor: 1 },
  ])('sizes the words of a $device', ({ device, written, editor }) => {
    setDevice(device)
    const settings = { ...getDefaultSettingsSnapshot(), markdownFontSize: 18 }
    useSettingsStore.setState({ settings })
    shellThatSends('3')
    expect(sizes()).toEqual(written)
    expect(useZoomStore.getState().editorZoomLevel).toBe(editor)
  })

  it('marks the page once the words are too large for one row', () => {
    setDevice('phone')
    const marked = ['1.35', '1.65', '1'].map((scale) => {
      shellThatSends(scale)
      return root.hasAttribute('data-large-text')
    })
    expect(marked).toEqual([false, true, false])
  })
})
