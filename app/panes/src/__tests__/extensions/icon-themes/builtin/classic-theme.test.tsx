import { describe, expect, it } from 'vitest'
import { classicIconTheme } from '@/extensions/icon-themes/builtin/classic-theme'

describe('classicIconTheme', () => {
  it('is registered under its id', () => {
    expect(classicIconTheme.id).toBe('classic')
  })

  it.each([
    [true, false],
    [true, true],
    [false, false],
  ])('renders a component for isDir=%s isExpanded=%s', (isDir, isExpanded) => {
    const result = classicIconTheme.getFileIcon('file.ts', isDir, isExpanded)
    expect(result.component).toBeTruthy()
  })
})
