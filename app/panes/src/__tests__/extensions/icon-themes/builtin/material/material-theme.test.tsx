import { describe, expect, it } from 'vitest'
import { materialIconTheme } from '@/extensions/icon-themes/builtin/material/material-theme'

describe('materialIconTheme', () => {
  it('is registered under its id', () => {
    expect(materialIconTheme.id).toBe('material')
  })

  it.each([['folder'], ['folder-open']] as const)(
    'renders a folder component for kind=%s',
    (kind) => {
      const result = materialIconTheme.getFileIcon('src', kind)
      expect(result.component).toBeTruthy()
    },
  )
})
