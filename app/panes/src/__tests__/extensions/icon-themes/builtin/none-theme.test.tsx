import { describe, expect, it } from 'vitest'
import { noneIconTheme } from '@/extensions/icon-themes/builtin/none-theme'

describe('noneIconTheme', () => {
  it('is registered under its id', () => {
    expect(noneIconTheme.id).toBe('none')
  })

  it.each([
    [true, false],
    [true, true],
    [false, false],
  ])('renders a component for isDir=%s isExpanded=%s', (isDir, isExpanded) => {
    const result = noneIconTheme.getFileIcon('file.ts', isDir, isExpanded)
    expect(result.component).toBeTruthy()
  })
})
