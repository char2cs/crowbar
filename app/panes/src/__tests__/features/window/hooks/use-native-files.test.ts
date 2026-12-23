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
  putEntities,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'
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

const badge = (owner: string, data: { text?: string; tone: string }) => ({
  owner,
  surface: 'row.badges',
  kind: 'badge' as const,
  data,
})
const subtitle = (...segments: [text: string, tone: string][]) => ({
  owner: 'git',
  surface: 'row.subtitle',
  kind: 'subtitle' as const,
  data: { segments: segments.map(([text, tone]) => ({ text, tone, mono: true })) },
})
const decorate = (decorations: SpaceDecorations) =>
  act(() => extensionStore.getState().keepDecorations('local', 'p1', decorations))
const at = (path: string) => `/repos/checkout/${path}`

describe('useNativeFiles git status', () => {
  beforeEach(() => extensionStore.setState(extensionStore.getInitialState(), true))

  it('marks each entry with the badge pushed for its file', () => {
    mount()
    decorate({
      file: {
        [at('src')]: [badge('git', { text: 'M', tone: 'warning' })],
        [at('src/pricing.ts')]: [badge('git', { text: 'M', tone: 'warning' })],
        [at('README.md')]: [badge('git', { text: 'U', tone: 'positive' })],
      },
    })
    const [src, readme] = last().files
    expect(src.git).toEqual({ letter: 'M', tone: 'warning' })
    expect(src.children?.[0].git).toEqual({ letter: 'M', tone: 'warning' })
    expect(readme.git).toEqual({ letter: 'U', tone: 'positive' })
  })

  it('gives a file beneath a directory reported whole, or ignored, the directory’s mark', () => {
    mount()
    decorate({ file: { [at('src')]: [badge('git', { text: 'U', tone: 'positive' })] } })
    expect(last().files[0].children?.[0].git).toEqual({ letter: 'U', tone: 'positive' })

    decorate({ file: { [at('src')]: [badge('git', { tone: 'muted' })] } })
    const [src, readme] = last().files
    expect(src).toMatchObject({ ignored: true, children: [{ ignored: true }] })
    expect(src).not.toHaveProperty('git')
    expect(readme.ignored).toBeFalsy()
  })

  it('does not spread a mark over the siblings of a marked child', () => {
    mount()
    decorate({
      file: {
        [at('src')]: [badge('git', { text: 'M', tone: 'warning' })],
        [at('src/other.ts')]: [badge('git', { text: 'M', tone: 'warning' })],
      },
    })
    expect(last().files[0].children?.[0]).not.toHaveProperty('git')
  })

  it('takes the first owner’s letter, and none once the badges are gone', () => {
    mount()
    decorate({
      file: {
        [at('README.md')]: [
          badge('git', { text: 'A', tone: 'positive' }),
          badge('lint', { text: '3', tone: 'negative' }),
        ],
      },
    })
    expect(last().files[1].git).toEqual({ letter: 'A', tone: 'positive' })
    decorate({})
    expect(last().files[1]).not.toHaveProperty('git')
  })

  it('heads the tree with the thread’s branch and counts, and as before without them', () => {
    mount()
    expect(last().header).not.toHaveProperty('branch')
    decorate({
      thread: { [CHAT]: [subtitle(['feat/x', 'muted'], ['+12', 'positive'], ['-3', 'negative'])] },
    })
    expect(last().header?.branch).toEqual({ name: 'feat/x', added: '+12', deleted: '-3' })
    decorate({})
    expect(last().header).not.toHaveProperty('branch')
  })

  it('reads the branch from the folder the thread owns', () => {
    act(() => putEntities('folder', [folderRecord({ id: 'f1', spaceId: 'p1', forThread: CHAT })]))
    mount()
    decorate({ folder: { f1: [subtitle(['main', 'muted'])] } })
    expect(last().header?.branch).toEqual({ name: 'main' })
  })
})
