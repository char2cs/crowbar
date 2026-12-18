import { afterEach, describe, expect, it } from 'vitest'
import { buildMermaidThemeVariables } from '@/features/editor/markdown/plate/mermaid/mermaid-theme'

afterEach(() => {
  document.documentElement.className = ''
  document.documentElement.removeAttribute('style')
})

describe('buildMermaidThemeVariables', () => {
  it.each([
    ['light', 'background', '#faf9f5'],
    ['light', 'mainBkg', '#ffffff'],
    ['dark', 'background', '#141413'],
    ['dark', 'primaryTextColor', '#f5f5f5'],
    ['dark', 'errorBkgColor', '#ef4444'],
  ])('falls back to the %s palette for %s', (mode, key, expected) => {
    document.documentElement.className = mode === 'dark' ? 'dark' : ''
    expect(buildMermaidThemeVariables()[key]).toBe(expected)
  })

  it('prefers a css variable defined on the page', () => {
    document.documentElement.style.setProperty('--background', '#123456')
    const variables = buildMermaidThemeVariables()
    expect(variables.background).toBe('#123456')
    expect(variables.edgeLabelBackground).toBe('#123456')
  })

  it('always provides a font family and every diagram colour', () => {
    const variables = buildMermaidThemeVariables()
    expect(variables.fontFamily).not.toBe('')
    expect(Object.values(variables).every((value) => value.length > 0)).toBe(true)
  })
})
