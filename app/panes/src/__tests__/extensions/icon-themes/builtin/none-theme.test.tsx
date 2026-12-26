import { describe, expect, it } from 'vitest'
import { noneIconTheme } from '@/extensions/icon-themes/builtin/none-theme'

describe('noneIconTheme', () => {
  it('is registered under its id', () => {
    expect(noneIconTheme.id).toBe('none')
  })

  it.each([['folder'], ['folder-open'], ['file']] as const)(
    'renders a component for kind=%s',
    (kind) => {
      const result = noneIconTheme.getFileIcon('file.ts', kind)
      expect(result.component).toBeTruthy()
    },
  )
})
