import { render, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ExtensionIcon, IconLoader } from '@/features/extension-page/extension-icon'
import { loadPhosphorIcon } from '@/entries/chat-pane/phosphor-set'

const drawn = (icon: string, load = loadPhosphorIcon) =>
  render(
    <IconLoader value={load}>
      <ExtensionIcon icon={icon} />
    </IconLoader>,
  ).container

const shown = (container: HTMLElement) => container.firstElementChild as HTMLElement

const SVG = '<svg viewBox="0 0 8 8"><path d="M0 0h8v8z"/></svg>'
const NAMESPACED = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"></svg>`

const masked = (element: HTMLElement) =>
  decodeURIComponent(element.style.getPropertyValue('--icon'))

describe('ExtensionIcon', () => {
  it.each(['tree-structure', 'airplane-takeoff', 'git-branch', 'lock-fill'])(
    'draws %s from the set it was given',
    async (name) => {
      const container = drawn(name)
      await waitFor(() => expect(shown(container).dataset.icon).toBe(name))
      expect(shown(container).tagName).toBe('svg')
    },
  )

  it.each([
    ['a name the set lacks', loadPhosphorIcon],
    ['a set that fails to load', () => Promise.reject(new Error('gone'))],
  ])('draws a puzzle piece for %s', async (_, load) => {
    const container = drawn('no-such-icon', load)
    await waitFor(() => expect(shown(container).dataset.icon).toBe('unknown'))
  })

  it('draws a puzzle piece where no set was given', async () => {
    const { container } = render(<ExtensionIcon icon="tree-structure" />)
    await waitFor(() => expect(shown(container).dataset.icon).toBe('unknown'))
  })

  it.each([
    ['a text without a namespace', SVG],
    ['a text with one', NAMESPACED],
    ['a text behind a prolog', `<?xml version="1.0"?>\n${NAMESPACED}`],
  ])('draws an SVG sent as %s as a picture that runs nothing', (_, svg) => {
    const element = shown(drawn(svg))
    expect(element.querySelector('svg')).toBeNull()
    expect(masked(element)).toContain('url("data:image/svg+xml,')
    expect(masked(element).match(/xmlns=/g)).toHaveLength(1)
  })

  it('draws anything else as the text it is', () => {
    expect(shown(drawn('🚀')).textContent).toBe('🚀')
  })
})
