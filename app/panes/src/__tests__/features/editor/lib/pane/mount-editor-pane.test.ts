import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { EditorHost } from '@/features/editor/host/editor-host'
import { mountEditorPane } from '@/features/editor/lib/pane/mount-editor-pane'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { isSelectionDragging } from '@/features/editor/lib/selection/selection-drag'

vi.mock('@/features/editor/monaco/theme/define-theme', () => ({
  defineMonacoTheme: (name: string) => `defined:${name}`,
}))

class FakeResizeObserver {
  observe() {}
  disconnect() {}
}

function fakeManager() {
  const updateOptions = vi.fn()
  const manager = {
    mountPane: vi.fn(),
    layoutPane: vi.fn(),
    getRawEditor: vi.fn(() => ({ updateOptions })),
  }
  return { manager: manager as unknown as EditorHost['manager'], spies: manager, updateOptions }
}

beforeEach(() => vi.stubGlobal('ResizeObserver', FakeResizeObserver))

describe('mountEditorPane', () => {
  it('mounts the pane into the container', () => {
    const { manager, spies } = fakeManager()
    const container = document.createElement('div')

    mountEditorPane({ manager, paneId: 'p1', container, onSelectionRelease: vi.fn() })

    expect(spies.mountPane).toHaveBeenCalledWith('p1', container)
  })

  it.each([
    ['the configured theme', 'crowbar-light', 'defined:crowbar-light'],
    ['the default theme when none is configured', '', 'defined:crowbar-dark'],
  ])('themes its editor with %s', (_name, theme, expected) => {
    useSettingsStore.setState((state) => ({ settings: { ...state.settings, theme } }))
    const { manager, updateOptions } = fakeManager()

    mountEditorPane({
      manager,
      paneId: 'p1',
      container: document.createElement('div'),
      onSelectionRelease: vi.fn(),
    })

    expect(updateOptions).toHaveBeenCalledWith({ theme: expected })
  })

  it('reports the end of a selection drag started in the container', () => {
    const { manager } = fakeManager()
    const container = document.createElement('div')
    const onSelectionRelease = vi.fn()
    mountEditorPane({ manager, paneId: 'p1', container, onSelectionRelease })

    container.dispatchEvent(new MouseEvent('pointerdown', { button: 0 }))
    expect(isSelectionDragging()).toBe(true)
    window.dispatchEvent(new MouseEvent('pointerup'))

    expect(onSelectionRelease).toHaveBeenCalledTimes(1)
  })

  it('stops tracking selection drags once disposed', () => {
    const { manager } = fakeManager()
    const container = document.createElement('div')
    const dispose = mountEditorPane({
      manager,
      paneId: 'p1',
      container,
      onSelectionRelease: vi.fn(),
    })

    dispose()
    container.dispatchEvent(new MouseEvent('pointerdown', { button: 0 }))

    expect(isSelectionDragging()).toBe(false)
  })
})
