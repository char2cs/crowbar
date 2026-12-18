import { describe, it, expect } from 'vitest'
import {
  splitLegacyEditorContent,
  toPersistedBuffers,
  upgradeLegacyBuffers,
  validateLoadedBuffers,
} from '@/features/panes/lib/layout/persisted-layout'
import type { Snapshot } from '@/features/panes/types/layout/snapshot'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { workspaceRef } from '@/lib/api/document/documents'
import type { WorkspaceLayout } from '@/features/panes/types/layout/workspace-layout'

function snapshotOf(buffers: object[], panes: Record<string, object>): Snapshot {
  return { buffers, panes } as unknown as Snapshot
}

const NEW_TAB = { id: 'nt-1', type: 'newTab', path: '', name: 'New Tab' }
const FILE = { id: 'e-1', type: 'editor', path: '/a.ts', name: 'a.ts' }
const ROOT_WITH_NEW_TAB = { id: 'root', editorTabIds: ['nt-1', 'e-1'], activeEditorTabId: 'nt-1' }
const SPLIT_PANE = { id: 'split', editorTabIds: ['nt-2'], activeEditorTabId: 'nt-2' }
const RETIRED_DIFF = { id: 'old-1', type: 'diff', path: 'diff://commit/abc/all-files' }
const COMMIT_DIFF = { id: 'old-1', type: 'commitDiff', wsId: 'w1', sha: 'abc1234' }
const TERMINAL = { id: 't-1', type: 'terminal', sessionId: 's', name: 'Terminal 1' }
const SAVED_REVIEW = { id: 'br-1', type: 'branchReview', wsId: 'w1', view: 'conversation' }
const NEW_TAB_PAGE = {
  id: 'p-1',
  type: 'newTabPage',
  path: 'new-tab://p-1',
  name: 'New Tab',
  workspaceId: 'w1',
}

function rootPane(editorTabIds: string[], activeEditorTabId: string | null) {
  return { root: { id: 'root', editorTabIds, activeEditorTabId } }
}

describe('validateLoadedBuffers', () => {
  const ROOT = { adoptInto: 'root' }
  const snapshot = snapshotOf([NEW_TAB, FILE], { root: ROOT_WITH_NEW_TAB, split: SPLIT_PANE })

  it('drops buffers whose content type no longer exists (e.g. the retired New Tab placeholder)', () => {
    expect(validateLoadedBuffers(snapshot, ROOT).buffers.map((b) => b.id)).toEqual(['e-1'])
  })

  it('strips their ids out of pane membership, so no id is left stranded', () => {
    expect(validateLoadedBuffers(snapshot, ROOT).panes.root.editorTabIds).toEqual(['e-1'])
  })

  it('repoints activeEditorTabId when it pointed at a dropped buffer', () => {
    const out = validateLoadedBuffers(snapshot, ROOT)
    expect(out.panes.root.activeEditorTabId).toBe('e-1')
    expect(out.panes.split.activeEditorTabId).toBeNull()
  })

  it("drops a buffer that is a pane's only tab, leaving it empty", () => {
    const soleUnknown = snapshotOf([NEW_TAB], rootPane(['nt-1'], 'nt-1'))

    const out = validateLoadedBuffers(soleUnknown, ROOT)
    expect(out.buffers.map((b) => b.id)).toEqual([])
    expect(out.panes.root.editorTabIds).toEqual([])
    expect(out.panes.root.activeEditorTabId).toBeNull()
  })

  describe('browser tabs', () => {
    const browser = (id: string, extra: object = {}) => ({
      id,
      type: 'browser',
      path: `browser://${id}`,
      name: 'Example',
      url: 'https://a.com',
      title: 'Example Domain',
      workspaceId: 'w1',
      ...extra,
    })
    const layoutOf = (...ids: string[]) =>
      snapshotOf([...ids.map((id) => browser(id)), FILE], rootPane([...ids, 'e-1'], ids[0]))

    it('round-trips url and title, and never carries a page load across a restart', () => {
      const live = { ...layoutOf('b-1'), buffers: [browser('b-1', { loading: true }), FILE] }

      const saved = toPersistedBuffers(live.buffers as unknown as PaneContent[])
      expect(saved[0]).not.toHaveProperty('loading')

      const out = validateLoadedBuffers({ ...live, buffers: saved } as unknown as Snapshot, ROOT)
      expect(out.buffers[0]).toMatchObject({
        id: 'b-1',
        url: 'https://a.com',
        title: 'Example Domain',
      })
      expect(out.panes.root.editorTabIds).toEqual(['b-1', 'e-1'])
    })

    it('restores as not loading even from a record that stored loading: true', () => {
      const stored = { ...layoutOf('b-1'), buffers: [browser('b-1', { loading: true })] }
      const out = validateLoadedBuffers(stored as unknown as Snapshot, ROOT)
      expect(out.buffers[0]).not.toHaveProperty('loading')
    })

    it('drops a tab whose id could not name a native webview, repairing its pane', () => {
      const out = validateLoadedBuffers(layoutOf('good_id-1', 'bad id!', 'a.b'), ROOT)
      expect(out.buffers.map((b) => b.id)).toEqual(['good_id-1', 'e-1'])
      expect(out.panes.root.editorTabIds).toEqual(['good_id-1', 'e-1'])
    })

    it('drops a tab with no usable url field', () => {
      const broken = { ...layoutOf('b-1'), buffers: [browser('b-1', { url: undefined })] }
      const out = validateLoadedBuffers(broken as unknown as Snapshot, ROOT)
      expect(out.buffers).toEqual([])
    })
  })

  it('heals a pre-existing stranded id even when nothing was dropped (Finding 1)', () => {
    const strandedOnly = snapshotOf([FILE], rootPane(['e-1', 'ghost'], 'ghost'))

    const out = validateLoadedBuffers(strandedOnly, ROOT)
    expect(out.panes.root.editorTabIds).toEqual(['e-1'])
    expect(out.panes.root.activeEditorTabId).toBe('e-1')
  })

  it('drops a buffer no pane lists — a leak from before C2 held is not restored', () => {
    const leaked = snapshotOf([FILE, TERMINAL], rootPane(['e-1'], 'e-1'))

    expect(validateLoadedBuffers(leaked, ROOT).buffers.map((b) => b.id)).toEqual(['e-1'])
  })

  it('re-homes an unsaved buffer no pane lists instead of dropping it', () => {
    const dirty = (id: string, path: string) => ({ id, type: 'editor', path, isDirty: true })
    const leaked = snapshotOf([FILE, dirty('e-2', '/b.ts'), dirty('e-3', '/c.ts')], {
      ...rootPane([], null),
      other: { id: 'other', editorTabIds: ['e-1'], activeEditorTabId: 'e-1' },
    })

    const out = validateLoadedBuffers(leaked, ROOT)

    expect(out.buffers.map((b) => b.id)).toEqual(['e-1', 'e-2', 'e-3'])
    expect(out.panes.root.editorTabIds).toEqual(['e-2', 'e-3'])
    expect(out.panes.root.activeEditorTabId).toBe('e-2')
  })

  it('keeps every unlisted buffer when asked to (a layout saved without views)', () => {
    const unlisted = snapshotOf([FILE], rootPane([], null))

    const out = validateLoadedBuffers(unlisted, { adoptInto: 'root', keepUnlisted: true })

    expect(out.buffers.map((b) => b.id)).toEqual(['e-1'])
    expect(out.panes.root.editorTabIds).toEqual(['e-1'])
  })

  it.each([
    ['a type this build no longer has', RETIRED_DIFF],
    ['a persisted commit diff, which no build opens any more', COMMIT_DIFF],
  ])('drops %s and keeps what it knows', (_, retired) => {
    const stale = snapshotOf([retired, FILE], rootPane(['old-1', 'e-1'], 'old-1'))

    const out = validateLoadedBuffers(stale, ROOT)

    expect(out.buffers.map((b) => b.id)).toEqual(['e-1'])
    expect(out.panes.root.editorTabIds).toEqual(['e-1'])
    expect(out.panes.root.activeEditorTabId).toBe('e-1')
  })

  it('drops a saved branch review, which no build opens any more, and keeps what it knows', () => {
    const saved = snapshotOf([SAVED_REVIEW, FILE], rootPane(['br-1', 'e-1'], 'br-1'))

    const out = validateLoadedBuffers(saved, ROOT)

    expect(out.buffers.map((b) => b.id)).toEqual(['e-1'])
    expect(out.panes.root.editorTabIds).toEqual(['e-1'])
    expect(out.panes.root.activeEditorTabId).toBe('e-1')
  })

  it('restores a New Tab page where it was, beside the layouts that predate it', () => {
    const live = snapshotOf([NEW_TAB_PAGE, NEW_TAB, FILE], rootPane(['e-1', 'p-1', 'nt-1'], 'p-1'))

    const saved = toPersistedBuffers(live.buffers)
    const out = validateLoadedBuffers({ ...live, buffers: saved }, ROOT)

    expect(out.buffers.map((b) => b.id)).toEqual(['p-1', 'e-1'])
    expect(out.buffers[0]).toEqual(live.buffers[0])
    expect(out.panes.root.editorTabIds).toEqual(['e-1', 'p-1'])
    expect(out.panes.root.activeEditorTabId).toBe('p-1')
  })
})

describe('upgradeLegacyBuffers', () => {
  const legacy = (buffers: object[]) => upgradeLegacyBuffers(buffers as unknown as PaneContent[])

  it('loads an editor buffer saved before documents had an authority as a workspace one', () => {
    const [buffer] = legacy([{ id: 'e-1', type: 'editor', path: 'src/a.ts', workspaceId: 'w1' }])
    expect(buffer).toMatchObject({ authority: 'workspace', path: 'src/a.ts', workspaceId: 'w1' })
  })

  it('names a legacy preview’s source as the document of its own workspace', () => {
    const [md, html] = legacy([
      { id: 'm', type: 'markdownPreview', sourceFilePath: 'README.md', workspaceId: 'w1' },
      { id: 'h', type: 'htmlPreview', sourceFilePath: 'site/index.html', workspaceId: 'w2' },
    ])
    expect(md).toMatchObject({
      source: { authority: 'workspace', workspaceId: 'w1', path: 'README.md' },
    })
    expect(html).toMatchObject({
      source: { authority: 'workspace', workspaceId: 'w2', path: 'site/index.html' },
    })
  })

  it('leaves a current buffer as it is', () => {
    const host = { id: 'e-2', type: 'editor', authority: 'host', path: '/a.ts', workspaceId: '' }
    expect(legacy([host])).toEqual([host])
  })
})

const LEGACY_BASE = { id: 'e-1', type: 'editor', authority: 'workspace', workspaceId: 'w1' }
const UNSAVED_LEGACY_BUFFER = {
  ...LEGACY_BASE,
  path: 'a.ts',
  content: 'a',
  savedContent: 'b',
  tokens: [],
  fileMissing: true,
}

describe('splitLegacyEditorContent', () => {
  const legacyLayout = (buffer: object) =>
    ({
      workspaceId: 'window',
      panes: {},
      buffers: [buffer],
      updatedAt: 7,
    }) as unknown as WorkspaceLayout
  const legacyBuffer = LEGACY_BASE

  it('moves legacy unsaved buffer text into drafts', () => {
    const { layout, drafts } = splitLegacyEditorContent(legacyLayout(UNSAVED_LEGACY_BUFFER))

    expect(drafts).toEqual([
      { uri: documentUri(workspaceRef('w1', 'a.ts')), text: 'a', savedText: 'b', updatedAt: 7 },
    ])
    expect(layout.buffers[0]).toMatchObject({ id: 'e-1', isDirty: true })
    for (const field of ['content', 'savedContent', 'tokens', 'fileMissing']) {
      expect(layout.buffers[0]).not.toHaveProperty(field)
    }
  })

  it('drops clean legacy buffer text without a draft', () => {
    const { layout, drafts } = splitLegacyEditorContent(
      legacyLayout({ ...legacyBuffer, path: 'a.ts', content: 'same', savedContent: 'same' }),
    )

    expect(drafts).toEqual([])
    expect(layout.buffers[0]).toEqual({ ...legacyBuffer, path: 'a.ts' })
  })
})
