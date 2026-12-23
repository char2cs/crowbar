import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { act, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { ROOT_PANE_POSITION } from '@/features/panes/types/pane/pane-position'
import { buildPaneContentStyle } from '@/features/panes/lib/layout/pane-border'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import {
  terminalMountCount,
  editorMountCount,
  renderPane,
  seedEditorTab,
  seedTerminalTab,
  seedNewTabPage,
  showEditorView,
  hideEditorView,
} from '@/__tests__/__fixtures__/panes/pane-container-setup'

beforeEach(() => {
  resetWindowPaneStoreForTests()
})

describe('PaneViews — chat/editor-view hosting', () => {
  afterEach(() => {
    setActiveWorkspaceId(null)
  })

  it('renders the chat, not NewTabView, when the pane has a chat and zero editor tabs', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })

    await renderPane(store)

    const chat = await screen.findByTestId('chat-chat-1')
    expect(chat).toHaveAttribute('data-runner-id', 'runner-1')
    expect(chat).toHaveAttribute('data-ws-id', 'w1')
    expect(chat).toHaveAttribute('data-visible', 'true')
    expect(screen.getByTestId('new-tab-marker')).not.toBeVisible()
    expect(chat).toBeVisible()
  })

  it('shows the empty editor view when editorOpen is on with zero editor tabs', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    showEditorView()

    await renderPane(store)

    const chat = await screen.findByTestId('chat-chat-1')
    expect(screen.getByTestId('new-tab-marker').closest('[hidden]')).toBeNull()
    expect(chat.closest('[hidden]')).toBeNull()
  })

  it('never remounts the chat when its pane crosses zero editor tabs in either direction', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })

    await renderPane(store)
    const chatWithZeroTabs = await screen.findByTestId('chat-chat-1')

    await act(async () => {
      seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    })
    const chatWithOneTab = screen.getByTestId('chat-chat-1')
    expect(chatWithOneTab).toBe(chatWithZeroTabs)
    expect(screen.getByTestId('tab-bar-marker')).toBeInTheDocument()

    await act(async () => {
      windowPaneStore.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-a')
    })
    const chatBackToZeroTabs = screen.getByTestId('chat-chat-1')
    expect(chatBackToZeroTabs).toBe(chatWithZeroTabs)
    expect(screen.queryByTestId('tab-bar-marker')).not.toBeInTheDocument()
  })

  it('renders the active tab content and no chat surface when the pane has editor tabs and no chat', async () => {
    const store = createWorkspaceStore('w1')
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

    await renderPane(store)

    expect(await screen.findByTestId('editor-marker-tab-a')).toBeInTheDocument()
    expect(screen.queryByTestId(/^chat-/)).not.toBeInTheDocument()
  })

  it('falls back to NewTabView when the pane has no chat and no editor tabs', async () => {
    const store = createWorkspaceStore('w1')

    await renderPane(store)

    expect(await screen.findByTestId('new-tab-marker')).toHaveAttribute(
      'data-pane-id',
      ROOT_PANE_ID,
    )
  })

  it('renders both the chat and the editor tab when the pane holds both', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

    await renderPane(store)

    expect(await screen.findByTestId('chat-chat-1')).toBeInTheDocument()
    expect(await screen.findByTestId('editor-marker-tab-a')).toBeInTheDocument()
  })

  it('a pane with both a chat and editor tabs, split toggled off, keeps both mounted — the just-activated tab shows, the chat hides', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    hideEditorView()

    await renderPane(store)

    const chat = await screen.findByTestId('chat-chat-1')
    const editorMarker = await screen.findByTestId('editor-marker-tab-a')
    expect(editorMarker).toBeInTheDocument()
    expect(editorMarker.closest('[hidden]')).toBeNull()
    expect(chat.closest('[hidden]')).not.toBeNull()
  })

  it('opening another file/terminal into a pane whose split was toggled off does not reopen the split', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    hideEditorView()

    seedEditorTab(store, ROOT_PANE_ID, 'tab-b')

    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorOpen).toBe(false)

    await renderPane(store)

    const chat = await screen.findByTestId('chat-chat-1')
    const editorMarker = await screen.findByTestId('editor-marker-tab-b')
    expect(editorMarker.closest('[hidden]')).toBeNull()
    expect(chat.closest('[hidden]')).not.toBeNull()
  })

  it('selecting the chat in the collapsed presentation hides the editor view instead, still mounted', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    hideEditorView()
    windowPaneStore.getState().paneActions.activateChatInPane(ROOT_PANE_ID)

    await renderPane(store)

    const chat = await screen.findByTestId('chat-chat-1')
    const editorMarker = await screen.findByTestId('editor-marker-tab-a')
    expect(editorMarker).toBeInTheDocument()
    expect(editorMarker.closest('[hidden]')).not.toBeNull()
    expect(chat.closest('[hidden]')).toBeNull()
  })

  it('keeps the chat mounted (same DOM node) across an editor-tab activation', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    seedEditorTab(store, ROOT_PANE_ID, 'tab-b')

    await renderPane(store)

    const chatBefore = await screen.findByTestId('chat-chat-1')

    await act(async () => {
      windowPaneStore.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, 'tab-a')
    })

    const chatAfter = screen.getByTestId('chat-chat-1')
    expect(chatAfter).toBe(chatBefore)
  })
})

describe('PaneViews — chat/editor-view arrangement (spec §7.2)', () => {
  afterEach(() => {
    setActiveWorkspaceId(null)
  })

  it('an unmeasured pane with the split on defaults to side by side: a divider, and the editor is not hidden', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

    await renderPane(store)

    const chat = await screen.findByTestId('chat-chat-1')
    const editorMarker = await screen.findByTestId('editor-marker-tab-a')
    expect(chat.closest('[hidden]')).toBeNull()
    expect(editorMarker.closest('[hidden]')).toBeNull()
    expect(screen.getByRole('separator')).toHaveAttribute('aria-orientation', 'vertical')
  })

  it('confines TabBar to the editor’s own box in side-by-side — never spanning over the chat column too', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

    await renderPane(store)

    const chat = await screen.findByTestId('chat-chat-1')
    const tabBar = screen.getByTestId('tab-bar-marker')
    const editorView = document.querySelector('[data-editor-view]')! as HTMLElement
    const chatView = document.querySelector('[data-chat-view]')!

    expect(editorView.contains(tabBar)).toBe(true)
    expect(chatView.contains(tabBar)).toBe(false)
    expect(editorView.contains(chat)).toBe(false)

    expect(chatView.contains(screen.getByTestId('chat-thread-header'))).toBe(true)

    expect(editorView.style.borderLeft).toBe('1px solid var(--border)')
    expect(editorView.style.borderTopLeftRadius).toBe('0px')
    expect(editorView.style.borderBottomLeftRadius).toBe('0px')
    expect(editorView.style.borderTopRightRadius).toBe('0px')
    expect(editorView.style.borderBottomRightRadius).toBe('0px')
  })

  it('with the split off, there is no divider — tabs, not a cramped split', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    hideEditorView()

    await renderPane(store)

    await screen.findByTestId('chat-chat-1')
    expect(screen.queryByRole('separator')).not.toBeInTheDocument()
  })

  async function withPaneBox<T>(width: number, height: number, run: () => Promise<T>): Promise<T> {
    const widthDesc = Object.getOwnPropertyDescriptor(Element.prototype, 'clientWidth')
    const heightDesc = Object.getOwnPropertyDescriptor(Element.prototype, 'clientHeight')
    Object.defineProperty(Element.prototype, 'clientWidth', {
      configurable: true,
      get: () => width,
    })
    Object.defineProperty(Element.prototype, 'clientHeight', {
      configurable: true,
      get: () => height,
    })
    try {
      return await run()
    } finally {
      if (widthDesc) Object.defineProperty(Element.prototype, 'clientWidth', widthDesc)
      if (heightDesc) Object.defineProperty(Element.prototype, 'clientHeight', heightDesc)
    }
  }

  it('a portrait pane stacks the two views vertically, with a horizontal-orientation divider', async () => {
    await withPaneBox(500, 1200, async () => {
      const store = createWorkspaceStore('w1')
      windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
      seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

      await renderPane(store)

      const chat = await screen.findByTestId('chat-chat-1')
      const editorMarker = await screen.findByTestId('editor-marker-tab-a')
      expect(chat.closest('[hidden]')).toBeNull()
      expect(editorMarker.closest('[hidden]')).toBeNull()
      expect(screen.getByRole('separator')).toHaveAttribute('aria-orientation', 'horizontal')
    })
  })

  it('confines TabBar to the editor’s own box in stacked too, not spanning the chat above it', async () => {
    await withPaneBox(500, 1200, async () => {
      const store = createWorkspaceStore('w1')
      windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
      seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

      await renderPane(store)

      const chat = await screen.findByTestId('chat-chat-1')
      const tabBar = screen.getByTestId('tab-bar-marker')
      const editorView = document.querySelector('[data-editor-view]')! as HTMLElement
      const chatView = document.querySelector('[data-chat-view]')!

      expect(editorView.contains(tabBar)).toBe(true)
      expect(chatView.contains(tabBar)).toBe(false)
      expect(editorView.contains(chat)).toBe(false)
      expect(chatView.contains(screen.getByTestId('chat-thread-header'))).toBe(true)

      const outerRef = document.createElement('div')
      Object.assign(
        outerRef.style,
        buildPaneContentStyle(ROOT_PANE_POSITION, { side: 'left', open: true }),
      )
      expect(editorView.style.borderTop).toBe('1px solid var(--border)')
      expect(editorView.style.borderTopLeftRadius).toBe('0px')
      expect(editorView.style.borderTopRightRadius).toBe('0px')
      expect(editorView.style.borderBottomLeftRadius).toBe(outerRef.style.borderBottomLeftRadius)
      expect(editorView.style.borderBottomRightRadius).toBe(outerRef.style.borderBottomRightRadius)
    })
  })

  describe('the chat follows the sidebar side (side by side)', () => {
    afterEach(() => {
      useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() })
    })

    it('sidebar on the right: the chat renders AFTER the editor, and the editor rounds/borders its RIGHT edge', async () => {
      useSettingsStore.setState((s) => ({
        settings: { ...s.settings, sidebarPosition: 'right' },
      }))
      const store = createWorkspaceStore('w1')
      windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
      seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

      await renderPane(store)

      await screen.findByTestId('chat-chat-1')
      const chatView = document.querySelector('[data-chat-view]')!
      const editorView = document.querySelector('[data-editor-view]')! as HTMLElement

      expect(
        Boolean(editorView.compareDocumentPosition(chatView) & Node.DOCUMENT_POSITION_FOLLOWING),
      ).toBe(true)
      expect(editorView.style.borderRight).toBe('1px solid var(--border)')
      expect(editorView.style.borderTopRightRadius).toBe('0px')
      expect(editorView.style.borderBottomRightRadius).toBe('0px')
      expect(editorView.style.borderTopLeftRadius).toBe('0px')
      expect(editorView.style.borderBottomLeftRadius).toBe('0px')
    })

    it('sidebar on the left (default): unchanged — the chat renders BEFORE the editor, rounding faces left', async () => {
      const store = createWorkspaceStore('w1')
      windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
      seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

      await renderPane(store)

      await screen.findByTestId('chat-chat-1')
      const chatView = document.querySelector('[data-chat-view]')!
      const editorView = document.querySelector('[data-editor-view]')! as HTMLElement

      expect(
        Boolean(chatView.compareDocumentPosition(editorView) & Node.DOCUMENT_POSITION_FOLLOWING),
      ).toBe(true)
      expect(editorView.style.borderLeft).toBe('1px solid var(--border)')
      expect(editorView.style.borderTopLeftRadius).toBe('0px')
      expect(editorView.style.borderBottomLeftRadius).toBe('0px')
    })

    it('stacked keeps the chat on TOP regardless of sidebar side — there is no left/right there', async () => {
      useSettingsStore.setState((s) => ({
        settings: { ...s.settings, sidebarPosition: 'right' },
      }))
      await withPaneBox(500, 1200, async () => {
        const store = createWorkspaceStore('w1')
        windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
        seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

        await renderPane(store)

        await screen.findByTestId('chat-chat-1')
        const chatView = document.querySelector('[data-chat-view]')!
        const editorView = document.querySelector('[data-editor-view]')! as HTMLElement

        expect(
          Boolean(chatView.compareDocumentPosition(editorView) & Node.DOCUMENT_POSITION_FOLLOWING),
        ).toBe(true)
        const outerRef = document.createElement('div')
        Object.assign(
          outerRef.style,
          buildPaneContentStyle(ROOT_PANE_POSITION, { side: 'right', open: true }),
        )
        expect(editorView.style.borderTop).toBe('1px solid var(--border)')
        expect(editorView.style.borderTopLeftRadius).toBe('0px')
        expect(editorView.style.borderTopRightRadius).toBe('0px')
        expect(editorView.style.borderBottomLeftRadius).toBe(outerRef.style.borderBottomLeftRadius)
        expect(editorView.style.borderBottomRightRadius).toBe(
          outerRef.style.borderBottomRightRadius,
        )
      })
    })
  })

  it('a landscape pane presents the two views side by side, with a vertical-orientation divider', async () => {
    await withPaneBox(1600, 500, async () => {
      const store = createWorkspaceStore('w1')
      windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
      seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

      await renderPane(store)

      await screen.findByTestId('chat-chat-1')
      expect(screen.getByRole('separator')).toHaveAttribute('aria-orientation', 'vertical')
    })
  })

  it('too small on both axes falls back to tabs even with the split on', async () => {
    await withPaneBox(300, 200, async () => {
      const store = createWorkspaceStore('w1')
      windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
      seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

      await renderPane(store)

      const chat = await screen.findByTestId('chat-chat-1')
      const editorMarker = await screen.findByTestId('editor-marker-tab-a')
      expect(editorMarker.closest('[hidden]')).toBeNull()
      expect(chat.closest('[hidden]')).not.toBeNull()
      expect(screen.queryByRole('separator')).not.toBeInTheDocument()
    })
  })

  it('never unmounts either view across an editorOpen toggle — same DOM nodes throughout', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')

    await renderPane(store)

    const chatBefore = await screen.findByTestId('chat-chat-1')
    const editorBefore = await screen.findByTestId('editor-marker-tab-a')

    await act(async () => {
      hideEditorView()
    })

    expect(screen.getByTestId('chat-chat-1')).toBe(chatBefore)
    expect(screen.getByTestId('editor-marker-tab-a')).toBe(editorBefore)

    await act(async () => {
      showEditorView()
    })

    expect(screen.getByTestId('chat-chat-1')).toBe(chatBefore)
    expect(screen.getByTestId('editor-marker-tab-a')).toBe(editorBefore)
  })

  it('does not remount the editor view — including a live terminal — when a chat lands in the pane', async () => {
    terminalMountCount.current = 0
    const store = createWorkspaceStore('w1')
    seedTerminalTab(store, ROOT_PANE_ID, 'term-a')

    await renderPane(store)

    const terminalBefore = await screen.findByTestId('terminal-marker-term-a')
    expect(terminalMountCount.current).toBe(1)

    await act(async () => {
      windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    })

    await screen.findByTestId('chat-chat-1')
    expect(screen.getByTestId('terminal-marker-term-a')).toBe(terminalBefore)
    expect(terminalMountCount.current).toBe(1)
  })

  it('does not remount the retained editor when the active tab switches to a non-editor buffer and back', async () => {
    editorMountCount.current = 0
    const store = createWorkspaceStore('w1')
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    seedNewTabPage(ROOT_PANE_ID, 'review-1')

    await renderPane(store)
    await act(async () => {
      windowPaneStore.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, 'tab-a')
    })

    const editorBefore = await screen.findByTestId('editor-marker-tab-a')
    expect(editorMountCount.current).toBe(1)
    expect((editorBefore.parentElement as HTMLElement).style.visibility).not.toBe('hidden')

    await act(async () => {
      windowPaneStore.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, 'review-1')
    })

    await screen.findByTestId('new-tab-marker')
    expect(screen.getByTestId('editor-marker-tab-a')).toBe(editorBefore)
    expect(editorMountCount.current).toBe(1)
    expect((editorBefore.parentElement as HTMLElement).style.visibility).toBe('hidden')

    await act(async () => {
      windowPaneStore.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, 'tab-a')
    })

    expect(screen.getByTestId('editor-marker-tab-a')).toBe(editorBefore)
    expect(editorMountCount.current).toBe(1)
    expect((editorBefore.parentElement as HTMLElement).style.visibility).not.toBe('hidden')
  })
})
