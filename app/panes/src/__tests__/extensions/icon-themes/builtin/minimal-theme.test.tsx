import { describe, expect, it } from 'vitest'
import { minimalIconTheme } from '@/extensions/icon-themes/builtin/minimal-theme'

describe('minimalIconTheme', () => {
  it('is registered under its id', () => {
    expect(minimalIconTheme.id).toBe('minimal')
  })

  it.each([['folder'], ['folder-open'], ['file']] as const)(
    'renders a component for kind=%s',
    (kind) => {
      const result = minimalIconTheme.getFileIcon('file.ts', kind)
      expect(result.component).toBeTruthy()
    },
  )
})
