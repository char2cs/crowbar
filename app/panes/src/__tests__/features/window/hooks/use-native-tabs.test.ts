import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeTabs } from '@/features/window/native-chrome/screen/native-tabs'
import { workspaceRef } from '@/lib/api/document/documents'
import { documentUri } from '@/features/editor/documents/document-ref'
import { resetEntities, seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { gitExtension, reviewTab } from '@/__tests__/__fixtures__/extension-page/git-extension'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const chrome = vi.hoisted(() => ({
  pushed: [] as NativeTabs[],
  listeners: new Set<(intent: NativeChromeIntent) => void>(),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  setNativeTabs: (tabs: NativeTabs) => chrome.pushed.push(tabs),
  onNativeChromeIntent: (cb: (intent: NativeChromeIntent) => void) => {
    chrome.listeners.add(cb)
    return () => chrome.listeners.delete(cb)
  },
}))
vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

const { markDocumentDirty } = await import('@/features/editor/lib/buffer/buffer-save')
const { useNativeTabs } = await import('@/features/window/hooks/use-native-tabs')

const send = (intent: NativeChromeIntent) =>
  act(() => chrome.listeners.forEach((listener) => listener(intent)))
const last = () => chrome.pushed.at(-1)!
const pane = () => {
  const s = windowPaneStore.getState()
  return s.panes[s.activePaneId]
}
const mount = () => renderHook(() => useNativeTabs(pane().id, 'ws-1'))

beforeEach(() => {
  chrome.pushed.length = 0
  chrome.listeners.clear()
  resetWindowPaneStoreForTests()
  resetEntities()
  act(() =>
    windowPaneStore.getState().paneActions.openChat('c1', { projectId: 'p1', workspaceId: 'ws-1' }),
  )
})

describe('useNativeTabs', () => {
  it('offers a terminal from +, and pushes an empty strip when it goes', () => {
    const { unmount } = mount()
    expect(last()).toEqual({
      tabs: [],
      newTabActions: [{ id: 'terminal', title: 'New Terminal', icon: 'TerminalWindow' }],
    })
    unmount()
    expect(last()).toEqual({ tabs: [], newTabActions: [] })
  })

  it.each([
    [
      'opens what + picks as the active tab',
      2,
      [
        ['terminal', false, true],
        ['terminal', true, true],
      ],
    ],
    ['opens a single picked tab as the active one', 1, [['terminal', true, true]]],
  ])('%s', (_name, picks, expected) => {
    mount()
    for (let n = 0; n < picks; n += 1) send({ type: 'newTab', actionId: 'terminal' })
    expect(last().tabs.map((t) => [t.kind, t.active, t.closable])).toEqual(expected)
  })

  it('says which file a file tab holds, and whether it has unsaved edits', () => {
    mount()
    act(() => {
      windowPaneStore
        .getState()
        .bufferActions.openContent(
          { type: 'editor', doc: workspaceRef('ws-1', 'src/pricing.ts'), name: 'pricing.ts' },
          { paneId: pane().id },
        )
    })
    act(() => markDocumentDirty(documentUri(workspaceRef('ws-1', 'src/pricing.ts'))))
    expect(last().tabs).toEqual([
      expect.objectContaining({
        title: 'pricing.ts',
        kind: 'file',
        path: 'src/pricing.ts',
        dirty: true,
      }),
    ])
  })
})

describe('useNativeTabs extension tabs', () => {
  beforeEach(() => {
    extensionStore.setState(extensionStore.getInitialState(), true)
    seedHomeTree('p1', { chats: [{ id: 'c1', repoId: '', title: 'Fix', order: 0 }] })
    extensionStore.getState().keepContributions('local', [gitExtension([reviewTab])])
  })

  it('offers the tab after the terminal and opens it from the intent, once per thread', () => {
    mount()
    expect(last().newTabActions.map((action) => action.id)).toEqual(['terminal', 'ext.git.review'])
    send({ type: 'newTab', actionId: 'ext.git.review' })
    send({ type: 'newTab', actionId: 'ext.git.review' })
    expect(last().tabs).toEqual([
      expect.objectContaining({ title: 'Branch review', kind: 'review', active: true }),
    ])
  })
})
