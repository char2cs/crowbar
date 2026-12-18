import { describe, expect, it } from 'vitest'
import { materialIconTheme } from '@/extensions/icon-themes/builtin/material/material-theme'

describe('materialIconTheme', () => {
  it('is registered under its id', () => {
    expect(materialIconTheme.id).toBe('material')
  })

  it.each([
    [true, false],
    [true, true],
  ])('renders a folder component for isExpanded=%s', (_isDir, isExpanded) => {
    const result = materialIconTheme.getFileIcon('src', true, isExpanded)
    expect(result.component).toBeTruthy()
  })
})
