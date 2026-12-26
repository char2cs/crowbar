import { describe, expect, it } from 'vitest'
import { compactIconTheme } from '@/extensions/icon-themes/builtin/compact-theme'

describe('compactIconTheme', () => {
  it('is registered under its id', () => {
    expect(compactIconTheme.id).toBe('compact')
  })

  it.each([['folder'], ['folder-open'], ['file']] as const)(
    'renders a component for kind=%s',
    (kind) => {
      const result = compactIconTheme.getFileIcon('file.ts', kind)
      expect(result.component).toBeTruthy()
    },
  )
})
