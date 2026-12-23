import { act, render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'
import { materialIconTheme } from '@/extensions/icon-themes/builtin/material/material-theme'
import { nextRegistryChange } from '@/__tests__/__fixtures__/icon-registry'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

describe('material icon theme, lazily loaded', () => {
  it('returns nothing before the icon set loads, then the material svg — and re-renders mounted icons', async () => {
    iconThemeRegistry.registerTheme(materialIconTheme)
    useSettingsStore.setState((s) => ({ settings: { ...s.settings, iconTheme: 'material' } }))

    expect(materialIconTheme.getFileIcon('main.go', 'file')).toEqual({})
    const { container } = render(<FileExplorerIcon fileName="main.go" />)
    const fallback = container.innerHTML

    await act(() => nextRegistryChange())

    expect(materialIconTheme.getFileIcon('main.go', 'file').svg).toContain('<svg')
    expect(container.innerHTML).not.toBe(fallback)
    expect(container.querySelector('span svg')).not.toBeNull()
  })
})
