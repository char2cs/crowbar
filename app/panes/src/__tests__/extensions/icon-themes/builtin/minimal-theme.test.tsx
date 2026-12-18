import { describe, expect, it } from 'vitest'
import { minimalIconTheme } from '@/extensions/icon-themes/builtin/minimal-theme'

describe('minimalIconTheme', () => {
  it('is registered under its id', () => {
    expect(minimalIconTheme.id).toBe('minimal')
  })

  it.each([
    [true, false],
    [true, true],
    [false, false],
  ])('renders a component for isDir=%s isExpanded=%s', (isDir, isExpanded) => {
    const result = minimalIconTheme.getFileIcon('file.ts', isDir, isExpanded)
    expect(result.component).toBeTruthy()
  })
})
