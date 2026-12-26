import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import {
  destroyWorkspaceStore,
  getAllActiveWorkspaceIds,
  getOrCreateWorkspaceStore,
  setActiveWorkspaceId,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { ROOT_PANE_POSITION, type PanePosition } from '@/features/panes/types/pane/pane-position'
import { buildPaneContentStyle } from '@/features/panes/lib/layout/pane-border'
import { nextVersion, seedChats } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  sidebarOpenOverride,
  centerDropPayload,
  renderPane,
  pushBuffer,
  seedEditorTab,
  seedTerminalTab,
  hideEditorView,
  showChatTabOnly,
} from '@/__tests__/__fixtures__/panes/pane-container-setup'
import { MobileIdeScreen } from '@/components/layout/mobile/mobile-ide-screen'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'

function recorded<A extends unknown[], R>(fn: (...args: A) => R, calls: unknown[][]) {
  return (...args: A): R => {
    calls.push(args)
    return fn(...args)
  }
}

type PaneActions = ReturnType<typeof windowPaneStore.getState>['paneActions']

function recordPaneActions(
  paneActions: PaneActions,
  calls: { moveCalls: unknown[][]; activateCalls: unknown[][] },
): PaneActions {
  return {
    ...paneActions,
    moveEditorTabToPane: recorded(paneActions.moveEditorTabToPane, calls.moveCalls),
    activateEditorTabInPane: recorded(paneActions.activateEditorTabInPane, calls.activateCalls),
  }
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
})

describe('PaneContainer under the phone IDE screen', () => {
  afterEach(() => useMobileScreenStore.setState({ screen: 'chat' }))

  it('leaves the editor on the IDE screen when its own layout changes underneath', async () => {
    const store = getOrCreateWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { workspaceId: 'w1' })
    seedEditorTab(store, ROOT_PANE_ID, 'under')
    await renderPane(store)
    act(() => useMobileScreenStore.getState().open('ide'))
    await act(async () => void render(<MobileIdeScreen hidden={false} />))
    const ide = screen.getByRole('region', { name: 'IDE' })
    expect(ide).toContainElement(screen.getByTestId('editor-marker-under'))

    act(() => showChatTabOnly())

    expect(ide).toContainElement(screen.getByTestId('editor-marker-under'))
  })
})

describe('PaneContainer — chat/editor-view hosting', () => {
  afterEach(() => {
    setActiveWorkspaceId(null)
  })

  it('replaces TabBar with ChatOnlyPaneHeader when the pane has a chat and zero editor tabs', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })

    await renderPane(store)

    await screen.findByTestId('chat-chat-1')
    expect(screen.queryByTestId('tab-bar-marker')).not.toBeInTheDocument()
    const row = screen.getByTestId('pane-top-row')
    expect(row).toHaveAttribute('data-tauri-drag-region')
    expect(screen.getByTestId('chat-thread-header')).toBeInTheDocument()
  })

  it('a split-zone drop of a tab from a DIFFERENT pane is rejected — a tab may never cross a pane boundary via drag', async () => {
    const store = createWorkspaceStore('w1')
    await renderPane(store)

    const moveCalls: unknown[][] = []
    const activateCalls: unknown[][] = []
    const paneActions = windowPaneStore.getState().paneActions
    windowPaneStore.setState({
      paneActions: recordPaneActions(paneActions, { moveCalls, activateCalls }),
    })

    const trigger = await screen.findByTestId('split-drop-trigger-right')
    await act(async () => {
      trigger.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    })

    expect(moveCalls).toHaveLength(0)
    expect(activateCalls).toHaveLength(0)
    const actions = windowPaneStore.getState().paneActions as unknown as Record<string, unknown>
    expect(actions.moveBufferToPane).toBeUndefined()
    expect(actions.activatePaneBuffer).toBeUndefined()
    expect(actions.addBufferToPane).toBeUndefined()
  })

  it('a center-zone drop of a tab from a DIFFERENT pane is rejected — the tab stays exactly where it was', async () => {
    const store = getOrCreateWorkspaceStore('w1')
    setActiveWorkspaceId('w1')

    const sourcePaneId = windowPaneStore
      .getState()
      .paneActions.splitPane(ROOT_PANE_ID, 'horizontal')
    if (!sourcePaneId) throw new Error('splitPane did not create a source pane')
    pushBuffer({
      id: 'moved-tab',
      type: 'editor',
      authority: 'workspace',
      path: '/moved.ts',
      name: 'moved.ts',
      isDirty: false,
      isVirtual: false,
      isPreview: false,
      workspaceId: 'w1',
    })
    windowPaneStore.getState().paneActions.addEditorTabToPane(sourcePaneId, {
      id: 'moved-tab',
      type: 'editor',
      name: 'moved.ts',
      workspaceId: 'w1',
    })
    centerDropPayload.current = { bufferId: 'moved-tab', paneId: sourcePaneId }

    await renderPane(store)

    const trigger = await screen.findByTestId('split-drop-trigger-center')
    await act(async () => {
      trigger.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    })

    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorTabIds ?? []).not.toContain(
      'moved-tab',
    )
    expect(windowPaneStore.getState().panes[sourcePaneId]?.editorTabIds).toContain('moved-tab')
  })
})

describe('PaneContainer — mousedown-capture pane activation', () => {
  afterEach(() => {
    setActiveWorkspaceId(null)
  })

  function makeRootPaneInactive(): void {
    const other = windowPaneStore
      .getState()
      .paneActions.splitPane(ROOT_PANE_ID, 'horizontal', undefined, 'after')!
    windowPaneStore.getState().paneActions.setActivePane(other)
  }

  it('activates an inactive pane on a mousedown whose target is merely NESTED inside a button, not the button itself', async () => {
    const store = createWorkspaceStore('w1')
    makeRootPaneInactive()

    await renderPane(store)
    expect(windowPaneStore.getState().activePaneId).not.toBe(ROOT_PANE_ID)

    const paneContainer = document.querySelector(`[data-pane-id="${ROOT_PANE_ID}"]`) as HTMLElement
    const nestedButton = document.createElement('button')
    const icon = document.createElement('span')
    nestedButton.appendChild(icon)
    paneContainer.appendChild(nestedButton)

    fireEvent.mouseDown(icon)

    expect(windowPaneStore.getState().activePaneId).toBe(ROOT_PANE_ID)
  })

  it('activates the pane on a mousedown landing on Monaco’s own real inputarea, despite it being a literal <textarea>', async () => {
    const store = createWorkspaceStore('w1')
    makeRootPaneInactive()

    await renderPane(store)
    expect(windowPaneStore.getState().activePaneId).not.toBe(ROOT_PANE_ID)

    const paneContainer = document.querySelector(`[data-pane-id="${ROOT_PANE_ID}"]`) as HTMLElement
    const monacoTextarea = document.createElement('textarea')
    monacoTextarea.className = 'inputarea monaco-mouse-cursor-text'
    paneContainer.appendChild(monacoTextarea)

    fireEvent.mouseDown(monacoTextarea)

    expect(windowPaneStore.getState().activePaneId).toBe(ROOT_PANE_ID)
  })

  it('still skips activation when the mousedown target IS ITSELF a real interactive control — the preserved exception', async () => {
    const store = createWorkspaceStore('w1')
    makeRootPaneInactive()

    await renderPane(store)
    expect(windowPaneStore.getState().activePaneId).not.toBe(ROOT_PANE_ID)

    const paneContainer = document.querySelector(`[data-pane-id="${ROOT_PANE_ID}"]`) as HTMLElement
    const button = document.createElement('button')
    paneContainer.appendChild(button)

    fireEvent.mouseDown(button)

    expect(windowPaneStore.getState().activePaneId).not.toBe(ROOT_PANE_ID)
  })

  it('activates an inactive pane on a mousedown landing inside the PORTALED editor surface — side by side with the chat (the reported "full split tab" case)', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    makeRootPaneInactive()

    await renderPane(store)
    expect(windowPaneStore.getState().activePaneId).not.toBe(ROOT_PANE_ID)

    const editorMarker = await screen.findByTestId('editor-marker-tab-a')
    fireEvent.mouseDown(editorMarker)

    expect(windowPaneStore.getState().activePaneId).toBe(ROOT_PANE_ID)
  })

  it('activates an inactive pane on a mousedown landing inside the portaled editor surface when the tab fills the WHOLE pane (collapsed presentation, editor selected over the chat)', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedEditorTab(store, ROOT_PANE_ID, 'tab-a')
    hideEditorView()
    makeRootPaneInactive()

    await renderPane(store)
    expect(windowPaneStore.getState().activePaneId).not.toBe(ROOT_PANE_ID)

    const editorMarker = await screen.findByTestId('editor-marker-tab-a')
    expect(editorMarker.closest('[hidden]')).toBeNull()
    fireEvent.mouseDown(editorMarker)

    expect(windowPaneStore.getState().activePaneId).toBe(ROOT_PANE_ID)
  })
})

describe('PaneContainer — the active-pane accent ring', () => {
  const paneBox = () => document.querySelector('[data-pane-content]') as HTMLElement
  const accent = () => document.querySelector('[data-pane-accent]') as HTMLElement

  function splitSoTheRingApplies() {
    return windowPaneStore
      .getState()
      .paneActions.splitPane(ROOT_PANE_ID, 'horizontal', undefined, 'after')!
  }

  it('leaves the pane box its neutral border in BOTH states — only the overlay changes', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    const other = splitSoTheRingApplies()
    windowPaneStore.getState().paneActions.setActivePane(ROOT_PANE_ID)

    await renderPane(store)

    expect(paneBox().style.borderTop).toBe('1px solid var(--pane-border)')

    await act(async () => {
      windowPaneStore.getState().paneActions.setActivePane(other)
    })

    expect(paneBox().style.borderTop).toBe('1px solid var(--pane-border)')
  })

  it('fades the overlay opacity between active and inactive, on the box’s own border geometry', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    const other = splitSoTheRingApplies()
    windowPaneStore.getState().paneActions.setActivePane(ROOT_PANE_ID)

    await renderPane(store)

    expect(accent().style.borderTop).toBe('var(--pane-accent-width) solid var(--pane-accent)')
    expect(accent().style.opacity).toBe('1')
    expect(accent().style.left).toBe(paneBox().style.marginLeft)
    expect(accent().style.top).toBe(paneBox().style.marginTop)
    expect(accent().style.right).toBe(paneBox().style.marginRight)
    expect(accent().style.bottom).toBe(paneBox().style.marginBottom)
    expect(accent().style.borderTopLeftRadius).toBe(paneBox().style.borderTopLeftRadius)
    expect(accent().style.borderBottomRightRadius).toBe(paneBox().style.borderBottomRightRadius)
    expect(accent().className).toContain('transition-opacity')

    await act(async () => {
      windowPaneStore.getState().paneActions.setActivePane(other)
    })

    expect(accent().style.opacity).toBe('0')
  })

  it('never rings a lone pane — there is nothing to distinguish it from', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    windowPaneStore.getState().paneActions.setActivePane(ROOT_PANE_ID)

    await renderPane(store)

    expect(accent().style.opacity).toBe('0')
  })
})

describe('PaneContainer — pane drop target', () => {
  it('publishes its own pane id on PANE_DROP_ATTR, not a bare presence flag', async () => {
    const store = createWorkspaceStore('w1')
    await renderPane(store)

    const container = document.querySelector('[data-pane-container]')!
    expect(container.getAttribute('data-pane-drop')).toBe(ROOT_PANE_ID)
  })

  it('carries no trace of the deleted dwell-to-remove overlay', async () => {
    const store = createWorkspaceStore('w1')
    await renderPane(store)

    expect(document.querySelector('[data-pane-removal]')).toBeNull()
  })

  it('a drop of this pane’s own tab keeps one copy of it and never makes a split', async () => {
    const store = createWorkspaceStore('w1')
    seedEditorTab(store, ROOT_PANE_ID, 'existing-tab')
    seedEditorTab(store, ROOT_PANE_ID, 'other-tab')
    windowPaneStore.getState().paneActions.activateEditorTabInPane(ROOT_PANE_ID, 'other-tab')
    await renderPane(store)
    const paneCount = Object.keys(windowPaneStore.getState().panes).length

    centerDropPayload.current = { bufferId: 'existing-tab', paneId: ROOT_PANE_ID }
    await act(async () => {
      fireEvent.click(await screen.findByTestId('split-drop-trigger-center'))
    })

    const state = windowPaneStore.getState()
    expect(Object.keys(state.panes)).toHaveLength(paneCount)
    expect(state.panes[ROOT_PANE_ID].editorTabIds).toEqual(['existing-tab', 'other-tab'])
    centerDropPayload.current = { bufferId: 'existing-tab', paneId: 'phantom-source-pane' }
  })
})

describe("PaneContainer — the identity row shares the pane's background/rounding", () => {
  afterEach(() => {
    sidebarOpenOverride.current = true
    setActiveWorkspaceId(null)
  })

  it('nests the tab-bar row inside the same rounded/clipped box as the content — not an unstyled sibling of it', async () => {
    const store = createWorkspaceStore('w1')
    await renderPane(store)

    const sharedBox = document.querySelector('[data-pane-content]')!
    const row = screen.getByTestId('tab-bar-marker')
    expect(sharedBox.contains(row)).toBe(true)
  })

  it("the shared box's rounding/border/gutter — not just data-pane-content alone — matches buildPaneContentStyle for the pane's actual edges (single pane, open left sidebar: right+bottom are real window edges)", async () => {
    const store = createWorkspaceStore('w1')
    await renderPane(store, { position: ROOT_PANE_POSITION })

    const sharedBox = document.querySelector('[data-pane-content]')! as HTMLElement
    const expected = buildPaneContentStyle(ROOT_PANE_POSITION, { side: 'left', open: true })
    const reference = document.createElement('div')
    Object.assign(reference.style, expected)
    expect(sharedBox.getAttribute('style')).toBe(reference.getAttribute('style'))

    expect(sharedBox.style.borderTopLeftRadius).toBe('var(--radius-lg)')
    expect(sharedBox.style.borderTopRightRadius).toBe('0px')
    expect(sharedBox.style.marginLeft).toBe('0px')
    expect(sharedBox.style.marginRight).toBe('0px')
  })

  it('an interior pane (touches no window edge) rounds and insets all four corners — the common multi-pane case', async () => {
    const interior: PanePosition = { atLeft: false, atTop: false, atRight: false, atBottom: false }
    const store = createWorkspaceStore('w1')
    await renderPane(store, { position: interior })

    const sharedBox = document.querySelector('[data-pane-content]')! as HTMLElement
    const expected = buildPaneContentStyle(interior, { side: 'left', open: true })
    const reference = document.createElement('div')
    Object.assign(reference.style, expected)
    expect(sharedBox.getAttribute('style')).toBe(reference.getAttribute('style'))
    expect(sharedBox.style.borderTopLeftRadius).toBe('var(--radius-lg)')
    expect(sharedBox.style.borderBottomRightRadius).toBe('var(--radius-lg)')
    expect(sharedBox.style.marginLeft).toBe('1px')
    expect(sharedBox.style.marginBottom).toBe('1px')
  })

  it('still flattens the corner at a REAL window edge once the sidebar collapses — not just the common shielded case', async () => {
    sidebarOpenOverride.current = false
    const store = createWorkspaceStore('w1')
    await renderPane(store, { position: ROOT_PANE_POSITION })

    const sharedBox = document.querySelector('[data-pane-content]')! as HTMLElement
    const expected = buildPaneContentStyle(ROOT_PANE_POSITION, { side: 'left', open: false })
    expect(expected.borderTopLeftRadius).toBe('0')
    expect(expected.marginLeft).toBe('0')

    const reference = document.createElement('div')
    Object.assign(reference.style, expected)
    expect(sharedBox.getAttribute('style')).toBe(reference.getAttribute('style'))
    expect(sharedBox.style.borderTopLeftRadius).toBe('0px')
    expect(sharedBox.style.borderLeftStyle).toBe('none')
    expect(sharedBox.style.marginLeft).toBe('0px')

    const row = screen.getByTestId('tab-bar-marker')
    expect(sharedBox.contains(row)).toBe(true)
  })
})

describe('PaneContainer — a pane in a view that is not on screen', () => {
  it.each([
    ['chat surface', 'chat-chat-1', 'data-active-pane'],
    ['terminal', 'terminal-marker-term-1', 'data-active'],
  ])('tells the %s it is not visible and not active', async (_, testId, activeAttribute) => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedTerminalTab(store, ROOT_PANE_ID, 'term-1')

    await renderPane(store, { showing: false })

    const surface = screen.getByTestId(testId)
    expect(surface.getAttribute('data-visible')).toBe('false')
    expect(surface.getAttribute(activeAttribute)).toBe('false')
  })

  it('still mounts everything — parked is not closed', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })
    seedTerminalTab(store, ROOT_PANE_ID, 'term-1')

    await renderPane(store, { showing: false })

    expect(screen.getByTestId('chat-chat-1')).toBeInTheDocument()
    expect(screen.getByTestId('terminal-marker-term-1')).toBeInTheDocument()
  })

  it('the showing pane is told the opposite', async () => {
    const store = createWorkspaceStore('w1')
    windowPaneStore.getState().paneActions.openChat('chat-1', { runnerId: 'runner-1' })

    await renderPane(store, { showing: true })

    expect(screen.getByTestId('chat-chat-1').getAttribute('data-visible')).toBe('true')
  })
})

describe('PaneContainer — the chat’s own workspace, not the ambient one', () => {
  afterEach(() => {
    getAllActiveWorkspaceIds().forEach((id) => destroyWorkspaceStore(id))
  })

  const chatRecord = (id: string, wsId: string) => ({
    id,
    workspaceId: wsId,
    title: id,
    liveRunnerId: '',
    terminalSessionId: '',
    activeProviderId: 'claude',
    working: false,
    version: nextVersion(),
    phase: 'dormant' as const,
    createdAt: '2026-01-01T00:00:00Z',
    order: 0,
    parentId: '',
  })

  it('hands the chat surface the workspace the CHAT belongs to', async () => {
    seedChats([chatRecord('chat-1', 'chat-1')])
    windowPaneStore
      .getState()
      .paneActions.openChat('chat-1', { runnerId: 'runner-1', workspaceId: 'chat-1' })

    await renderPane(createWorkspaceStore('w-onscreen'))

    expect(await screen.findByTestId('chat-chat-1')).toHaveAttribute('data-ws-id', 'chat-1')
  })

  it('falls back to the ambient workspace while nothing can name an owner yet', async () => {
    windowPaneStore.getState().paneActions.openChat('chat-unknown')

    await renderPane(createWorkspaceStore('w-onscreen'))

    expect(await screen.findByTestId('chat-chat-unknown')).toHaveAttribute(
      'data-ws-id',
      'w-onscreen',
    )
  })

  it("shows the chat's own title in its header even while a DIFFERENT workspace is ambient", async () => {
    seedChats([chatRecord('chat-1', 'chat-1')])
    windowPaneStore
      .getState()
      .paneActions.openChat('chat-1', { runnerId: 'runner-1', workspaceId: 'chat-1' })

    await renderPane(createWorkspaceStore('w-onscreen'))

    expect(await screen.findByTestId('chat-thread-header')).toHaveTextContent('chat-1')
  })

  it("hands the editor area's actions the CHAT's own workspace, not the ambient one", async () => {
    seedChats([chatRecord('chat-1', 'chat-1')])
    windowPaneStore
      .getState()
      .paneActions.openChat('chat-1', { runnerId: 'runner-1', workspaceId: 'chat-1' })

    await renderPane(createWorkspaceStore('w-onscreen'))

    fireEvent.click(await screen.findByTestId('open-editor'))

    expect(await screen.findByTestId('new-tab-marker')).toHaveAttribute('data-ws-id', 'chat-1')
  })

  it("offers no editor actions while the chat's own owner is still unresolved", async () => {
    windowPaneStore.getState().paneActions.openChat('chat-unknown')

    await renderPane(createWorkspaceStore('w-onscreen'))

    await screen.findByTestId('chat-thread-header')
    expect(screen.queryByTestId('open-editor')).not.toBeInTheDocument()
    expect(screen.getByTestId('new-tab-marker')).toHaveAttribute('data-ws-id', '')
  })
})
