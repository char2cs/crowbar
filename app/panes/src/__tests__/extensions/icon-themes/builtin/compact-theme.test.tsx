import { describe, expect, it } from 'vitest'
import { compactIconTheme } from '@/extensions/icon-themes/builtin/compact-theme'

describe('compactIconTheme', () => {
  it('is registered under its id', () => {
    expect(compactIconTheme.id).toBe('compact')
  })

  it.each([
    [true, false],
    [true, true],
    [false, false],
  ])('renders a component for isDir=%s isExpanded=%s', (isDir, isExpanded) => {
    const result = compactIconTheme.getFileIcon('file.ts', isDir, isExpanded)
    expect(result.component).toBeTruthy()
  })
})
