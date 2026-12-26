import { describe, expect, it } from 'vitest'
import type { PaneChannel } from '@/sdk/pane/pane-channel'
import { PaneClient } from '@/sdk/pane/pane-client'
import { followTheme } from '@/sdk/theme/theme'

function deliverTheme(channel: PaneChannel, tokens: Record<string, string>) {
  channel.onmessage?.(JSON.stringify({ sdk: 1, kind: 'theme', tokens }))
}

describe('followTheme', () => {
  it('publishes the tokens, replaces them on change and drops ones no longer sent', () => {
    const channel: PaneChannel = { post: () => {}, onmessage: null }
    const root = document.createElement('div')
    const stop = followTheme(new PaneClient(channel, 'core.chat'), root)
    deliverTheme(channel, { 'color-bg': '#111', 'radius.sm': '6px' })
    expect(root.style.getPropertyValue('--color-bg')).toBe('#111')
    deliverTheme(channel, { 'color-bg': '#222' })
    expect(root.style.getPropertyValue('--color-bg')).toBe('#222')
    expect(root.style.getPropertyValue('--radius.sm')).toBe('')
    stop()
    expect(root.style.getPropertyValue('--color-bg')).toBe('')
  })

  it.each([
    ['the first theme', [], { 'theme-type': 'light', primary: '#111111' }, false],
    [
      'a change of colours',
      [{ 'theme-type': 'light', primary: '#111111' }],
      { 'theme-type': 'light', primary: '#222222' },
      true,
    ],
    [
      'a change of mode',
      [{ 'theme-type': 'light', primary: '#111111' }],
      { 'theme-type': 'dark', primary: '#333333' },
      false,
    ],
    [
      'a change of colours after a change of mode',
      [
        { 'theme-type': 'light', primary: '#111111' },
        { 'theme-type': 'dark', primary: '#333333' },
      ],
      { 'theme-type': 'dark', primary: '#444444' },
      true,
    ],
  ])('%s sets the crossfade to %s', (_name, before, tokens, fades) => {
    const channel: PaneChannel = { post: () => {}, onmessage: null }
    const root = document.createElement('div')
    const stop = followTheme(new PaneClient(channel, 'core.chat'), root)
    before.forEach((earlier) => deliverTheme(channel, earlier))
    deliverTheme(channel, tokens)
    expect(root.hasAttribute('data-theme-crossfade')).toBe(fades)
    stop()
    expect(root.hasAttribute('data-theme-crossfade')).toBe(false)
  })

  it('publishes the tone, surface, border, radius and font tokens as CSS variables', () => {
    const channel: PaneChannel = { post: () => {}, onmessage: null }
    const root = document.createElement('div')
    const stop = followTheme(new PaneClient(channel, 'core.chat'), root)
    const tokens = {
      positive: '#4e7a36',
      negative: '#b8422c',
      warning: '#d9a441',
      muted: '#6a6a65',
      accent: '#606c38',
      surface: '#fcfcfa',
      border: '#0000001a',
      radius: '10px',
      font: '"Cal Sans UI", sans-serif',
    }
    deliverTheme(channel, tokens)
    for (const [name, value] of Object.entries(tokens)) {
      expect(root.style.getPropertyValue(`--${name}`), name).toBe(value)
    }
    stop()
  })
})
