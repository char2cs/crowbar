import { describe, expect, it } from 'vitest'
import { classicIconTheme } from '@/extensions/icon-themes/builtin/classic-theme'

describe('classicIconTheme', () => {
  it('is registered under its id', () => {
    expect(classicIconTheme.id).toBe('classic')
  })

  it.each([['folder'], ['folder-open'], ['file']] as const)(
    'renders a component for kind=%s',
    (kind) => {
      const result = classicIconTheme.getFileIcon('file.ts', kind)
      expect(result.component).toBeTruthy()
    },
  )
})
