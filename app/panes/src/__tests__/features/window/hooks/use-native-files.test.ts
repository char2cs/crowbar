import { act, renderHook } from '@testing-library/react'
import { createElement, type ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeFiles } from '@/features/window/native-chrome/screen/native-files'
import { useFileTreeStore } from '@/features/file-explorer/file-explorer-tree-store'
import { useFocusedWorkspaceContextStore } from '@/features/window/stores/focus/focused-workspace-context-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { getOrCreateWorkspaceStore } from '@/features/workspace/stores/registry/workspace-store-registry'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import * as documents from '@/features/editor/documents/open/open-document'
import * as editorSurface from '@/features/panes/lib/buffer/editor-surface-loader'
import { workspaceRef } from '@/lib/api/document/documents'
import {
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { extensionStore } from '@/core/entities/extension/extension-store'
import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'

const chrome = vi.hoisted(() => ({
  pushed: [] as NativeFiles[],
  listeners: new Set<(intent: NativeChromeIntent) => void>(),
}))
vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  setNativeFiles: (files: NativeFiles) => chrome.pushed.push(files),
  onNativeChromeIntent: (cb: (intent: NativeChromeIntent) => void) => {
    chrome.listeners.add(cb)
    return () => chrome.listeners.delete(cb)
  },
}))
const opened = { settle: null as null | (() => void) }
const open = vi
  .spyOn(documents, 'openDocument')
  .mockImplementation(() => new Promise((resolve) => (opened.settle = () => resolve(null))))

const surface = { settle: null as null | (() => void) }
vi.spyOn(editorSurface, 'preloadEditorFor').mockImplementation(
  () => new Promise<void>((resolve) => (surface.settle = resolve)),
)

const { useNativeFiles } = await import('@/features/window/hooks/use-native-files')

const WS = 'ws-files'
const CHAT = 'chat-1'
const wrapper = ({ children }: { children: ReactNode }) =>
  createElement(WorkspaceStoreContext.Provider, { value: getOrCreateWorkspaceStore(WS) }, children)
const mount = () => renderHook(() => useNativeFiles(WS, CHAT), { wrapper })
const send = (intent: NativeChromeIntent) =>
  act(() => chrome.listeners.forEach((listener) => listener(intent)))
const last = () => chrome.pushed.at(-1)!

beforeEach(() => {
  chrome.pushed.length = 0
  chrome.listeners.clear()
  open.mockClear()
  useFileTreeStore.setState({ expandedPathsByWorkspace: {} })
  resetEntities()
  seedProjects([projectDTO({ id: 'p1', name: 'Rabbyte Local' })])
  seedHomeTree('p1', { chats: [{ id: CHAT, repoId: '', title: 'Nightly bug', order: 0 }] })
  useFocusedWorkspaceContextStore.setState({ workspaceId: WS, rootPath: '/repos/checkout' })
  useMobileScreenStore.setState({ screen: 'ide', filesOpen: true })
  const store = getOrCreateWorkspaceStore(WS)
  store.getState().fileTreeActions.setFiles([
    {
      name: 'src',
      path: 'src',
      isDir: true,
      children: [{ name: 'pricing.ts', path: 'src/pricing.ts', isDir: false }],
    },
    { name: 'README.md', path: 'README.md', isDir: false },
  ])
})

describe('useNativeFiles', () => {
  it('pushes an undecorated workspace’s tree without status marks, and an empty one when it goes', () => {
    const { unmount } = mount()
    expect(last().header).toMatchObject({
      lead: { kind: 'project', project: { name: 'Rabbyte Local' } },
      route: { kind: 'project', name: 'Rabbyte Local' },
    })
    const [src, readme] = last().files
    expect(readme).toMatchObject({ name: 'README.md', path: 'README.md', isDir: false })
    expect(src.children?.[0]).toMatchObject({ name: 'pricing.ts', path: 'src/pricing.ts' })
    expect(src).not.toHaveProperty('git')
    unmount()
    expect(last().files).toEqual([])
    expect(last().header).toBeNull()
  })

  it('folds a folder the drawer asks to open, and says so in the next push', () => {
    mount()
    send({ type: 'toggleDir', path: 'src' })
    expect(last().expanded).toEqual(['src'])
  })

  it.each([{ type: 'openSettings' }, { type: 'closeFiles' }, { type: 'tap', id: 'x' }] as const)(
    'ignores the $type intent',
    (intent) => {
      mount()
      send(intent)
      expect(open).not.toHaveBeenCalled()
      expect(last().expanded).toEqual([])
    },
  )

  it('opens a picked file as a preview and slides the drawer away once its tab can draw', async () => {
    mount()
    send({ type: 'openFile', path: 'README.md' })
    expect(open).toHaveBeenCalledWith(
      workspaceRef(WS, 'README.md'),
      expect.objectContaining({ preview: true }),
    )
    expect(useMobileScreenStore.getState().filesOpen).toBe(true)
    await act(async () => opened.settle!())
    expect(useMobileScreenStore.getState().filesOpen).toBe(true)
    await act(async () => surface.settle!())
    expect(useMobileScreenStore.getState().filesOpen).toBe(false)
  })
})

const decorate = (decorations: SpaceDecorations) =>
  act(() => extensionStore.getState().keepDecorations('local', 'p1', decorations))
const marked = {
  owner: 'git',
  surface: 'row.badges',
  kind: 'badge' as const,
  data: { text: 'M', tone: 'warning' },
}
const branched = {
  owner: 'git',
  surface: 'row.subtitle',
  kind: 'subtitle' as const,
  data: { segments: [{ text: 'feat/x', tone: 'muted', mono: true }] },
}

describe('useNativeFiles git status', () => {
  beforeEach(() => extensionStore.setState(extensionStore.getInitialState(), true))

  it('carries a file’s badge on its entry and the thread’s branch on the header', () => {
    mount()
    decorate({
      file: { '/repos/checkout/src/pricing.ts': [marked] },
      thread: { [CHAT]: [branched] },
    })
    expect(last().files[0].children?.[0].git).toEqual({ letter: 'M', tone: 'warning' })
    expect(last().header?.branch).toEqual({ name: 'feat/x' })
    decorate({})
    expect(last().files[0].children?.[0]).not.toHaveProperty('git')
    expect(last().header).not.toHaveProperty('branch')
  })
})
