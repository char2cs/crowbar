import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { minimalIconTheme } from '@/extensions/icon-themes/builtin/minimal-theme'
import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

describe('FileExplorerIcon', () => {
  afterEach(() => iconThemeRegistry.unregisterTheme(minimalIconTheme.id))

  it('renders the active theme icon at the requested size', () => {
    iconThemeRegistry.registerTheme(minimalIconTheme)
    useSettingsStore.setState((s) => ({ settings: { ...s.settings, iconTheme: 'minimal' } }))

    const { container } = render(<FileExplorerIcon fileName="main.go" size={28} />)

    const svg = container.querySelector('svg')
    expect(svg?.getAttribute('width')).toBe('28')
    expect(svg?.getAttribute('height')).toBe('28')
  })

  it.each([
    { name: 'badges a symlink', isSymlink: true, badged: true },
    { name: 'draws a plain icon for a non-symlink', isSymlink: false, badged: false },
  ])('$name', ({ isSymlink, badged }) => {
    render(<FileExplorerIcon fileName="plain.txt" isSymlink={isSymlink} />)

    expect(screen.queryByRole('img', { name: 'Symlink' }) !== null).toBe(badged)
  })
})
