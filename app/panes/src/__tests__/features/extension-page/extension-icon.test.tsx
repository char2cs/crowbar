import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ExtensionIcon } from '@/features/extension-page/extension-icon'

const drawn = (icon: string) =>
  render(<ExtensionIcon icon={icon} />).container.firstElementChild as HTMLElement

const SVG = '<svg viewBox="0 0 8 8"><path d="M0 0h8v8z"/></svg>'
const NAMESPACED = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"></svg>`

const masked = (element: HTMLElement) =>
  decodeURIComponent(element.style.getPropertyValue('--icon'))

describe('ExtensionIcon', () => {
  it.each([
    ['tree-structure', 'tree-structure'],
    ['git-branch', 'git-branch'],
    ['folder', 'folder'],
    ['no-such-icon', 'unknown'],
  ])('draws the named icon %s', (name, shown) => {
    expect(drawn(name).dataset.icon).toBe(shown)
  })

  it.each([
    ['a text without a namespace', SVG],
    ['a text with one', NAMESPACED],
    ['a text behind a prolog', `<?xml version="1.0"?>\n${NAMESPACED}`],
  ])('draws an SVG sent as %s as a picture that runs nothing', (_, svg) => {
    const element = drawn(svg)
    expect(element.querySelector('svg')).toBeNull()
    expect(masked(element)).toContain('url("data:image/svg+xml,')
    expect(masked(element).match(/xmlns=/g)).toHaveLength(1)
  })

  it('draws anything else as the text it is', () => {
    expect(drawn('🚀').textContent).toBe('🚀')
  })
})
