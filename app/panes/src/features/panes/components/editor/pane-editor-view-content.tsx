import {
  lazy,
  Suspense,
  useEffect,
  useMemo,
  useRef,
  type CSSProperties,
  type RefObject,
} from 'react'
import type { ExtensionPageContent } from '@/features/extension-page/content/extension-page-content'
import { useBuffersByIds } from '@/features/workspace/stores/hooks/use-buffer-store'
import type { BrowserContent } from '@/features/panes/types/content/browser-content'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import type { TerminalContent } from '@/features/panes/types/content/terminal-content'
import {
  clearEditorPortalEntry,
  setEditorPortalEntry,
} from '@/features/panes/lib/buffer/editor-portal-registry'
import { NewTabView } from '../content/new-tab-view'
import { renderPaneContent } from '../pane-content-registry'
import { sidebarSurfaceOf, sidebarSurfaceRoot } from '@/features/panes/lib/chat/sidebar-surface'
import { TerminalPane } from '../content/terminal-pane'

const BrowserPane = lazy(() =>
  import('@/features/browser/browser-pane').then((m) => ({ default: m.BrowserPane })),
)

const ExtensionPageSurfaces = lazy(() =>
  import('@/features/extension-page/extension-page-surfaces').then((m) => ({
    default: m.ExtensionPageSurfaces,
  })),
)

const EDITOR = 'editor'
const EXTENSION_PAGE = 'extensionPage'
const TERMINAL = 'terminal'
const BROWSER = 'browser'
const SURFACE_CLASS = 'absolute inset-0 outline-none'
const HIDDEN_STYLE: CSSProperties = { visibility: 'hidden' }

type EditorBufferShell = Pick<EditorContent, 'id' | 'path' | 'name' | 'type'>
type PaneRenderBuffer = Exclude<PaneContent, EditorContent> | EditorBufferShell
type GenericBuffer = Exclude<
  PaneRenderBuffer,
  TerminalContent | BrowserContent | ExtensionPageContent | EditorBufferShell
>

interface PaneEditorViewContentProps {
  paneId: string
  wsId: string | null
  editorTabIds: string[]
  activeEditorTabId: string | null | undefined
  editorViewHidden: boolean
  isActivePane: boolean
  showing: boolean
  dropTargeted?: boolean
}

interface EditorSurfaceState {
  hasEditor: boolean
  activeEditorBufferId: string | null
  isActiveSurface: boolean
  showing: boolean
}

function shellOf(buffer: PaneContent): PaneRenderBuffer {
  if (buffer.type !== EDITOR) return buffer
  return {
    id: buffer.id,
    path: buffer.path,
    name: buffer.name,
    type: buffer.type,
  } satisfies EditorBufferShell
}

function isTerminal(buffer: PaneRenderBuffer): buffer is TerminalContent {
  return buffer.type === TERMINAL
}

function isBrowser(buffer: PaneRenderBuffer): buffer is BrowserContent {
  return buffer.type === BROWSER
}

function isExtensionPage(buffer: PaneRenderBuffer): buffer is ExtensionPageContent {
  return buffer.type === EXTENSION_PAGE
}

function isGeneric(buffer: PaneRenderBuffer): buffer is GenericBuffer {
  return ![TERMINAL, BROWSER, EDITOR, EXTENSION_PAGE].includes(buffer.type)
}

function publishEditorSurface(
  paneId: string,
  node: HTMLDivElement | null,
  surface: EditorSurfaceState,
): (() => void) | undefined {
  if (!surface.hasEditor || !node) return undefined
  const { activeEditorBufferId, isActiveSurface, showing } = surface
  setEditorPortalEntry(paneId, { node, activeEditorBufferId, isActiveSurface, showing })
  return () => clearEditorPortalEntry(paneId, node)
}

function useEditorPortal(
  paneId: string,
  targetRef: RefObject<HTMLDivElement | null>,
  surface: EditorSurfaceState,
): void {
  const { hasEditor, activeEditorBufferId, isActiveSurface, showing } = surface
  useEffect(
    () =>
      publishEditorSurface(paneId, targetRef.current, {
        hasEditor,
        activeEditorBufferId,
        isActiveSurface,
        showing,
      }),
    [paneId, targetRef, hasEditor, activeEditorBufferId, isActiveSurface, showing],
  )
}

function TerminalSurface({
  buffer,
  paneId,
  isActive,
  isActivePane,
  showing,
}: {
  buffer: TerminalContent
  paneId: string
  isActive: boolean
  isActivePane: boolean
  showing: boolean
}) {
  return (
    <div
      {...sidebarSurfaceRoot(sidebarSurfaceOf(buffer.type))}
      className={SURFACE_CLASS}
      style={isActive ? undefined : HIDDEN_STYLE}
    >
      <TerminalPane
        sessionId={buffer.sessionId}
        bufferId={buffer.id}
        paneId={paneId}
        workspaceId={buffer.workspaceId}
        initialCommand={buffer.initialCommand}
        workingDirectory={buffer.workingDirectory}
        isActive={isActive && isActivePane}
        isVisible={isActive && showing}
      />
    </div>
  )
}

function BrowserSurface({
  buffer,
  paneId,
  isActive,
  visible,
}: {
  buffer: BrowserContent
  paneId: string
  isActive: boolean
  visible: boolean
}) {
  return (
    <div
      {...sidebarSurfaceRoot(sidebarSurfaceOf(buffer.type))}
      className={SURFACE_CLASS}
      style={isActive ? undefined : HIDDEN_STYLE}
    >
      <Suspense fallback={null}>
        <BrowserPane paneId={paneId} bufferId={buffer.id} visible={visible} />
      </Suspense>
    </div>
  )
}

function useShownBuffers({
  editorTabIds,
  activeEditorTabId,
  editorViewHidden,
}: Pick<PaneEditorViewContentProps, 'editorTabIds' | 'activeEditorTabId' | 'editorViewHidden'>) {
  const rawPaneBuffers = useBuffersByIds(editorTabIds)
  const paneBuffers = useMemo(() => rawPaneBuffers.map(shellOf), [rawPaneBuffers])
  const activeBuffer = useMemo(() => {
    if (!activeEditorTabId) return null
    return paneBuffers.find((b) => b.id === activeEditorTabId) || null
  }, [paneBuffers, activeEditorTabId])
  const isEditorTabActive = activeBuffer?.type === EDITOR && !editorViewHidden
  return {
    paneBuffers,
    activeBuffer,
    isEditorTabActive,
    hasOpenEditorBuffer: paneBuffers.some((b) => b.type === EDITOR),
    activeEditorBufferId: activeBuffer?.type === EDITOR ? activeBuffer.id : null,
    genericBuffer: activeBuffer && isGeneric(activeBuffer) ? activeBuffer : null,
  }
}

interface SurfaceListProps {
  buffers: PaneRenderBuffer[]
  paneId: string
  activeBufferId: string | null
  editorViewHidden: boolean
  isActivePane: boolean
  showing: boolean
  dropTargeted: boolean
}

function TerminalSurfaces({ buffers, paneId, activeBufferId, ...rest }: SurfaceListProps) {
  return buffers.flatMap((b) =>
    isTerminal(b)
      ? [
          <TerminalSurface
            key={b.id}
            buffer={b}
            paneId={paneId}
            isActive={b.id === activeBufferId && !rest.editorViewHidden}
            isActivePane={rest.isActivePane}
            showing={rest.showing}
          />,
        ]
      : [],
  )
}

function BrowserSurfaces({ buffers, paneId, activeBufferId, ...rest }: SurfaceListProps) {
  return buffers.flatMap((b) => {
    if (!isBrowser(b)) return []
    const isActive = b.id === activeBufferId && !rest.editorViewHidden
    return [
      <BrowserSurface
        key={b.id}
        buffer={b}
        paneId={paneId}
        isActive={isActive}
        visible={isActive && rest.showing && !rest.dropTargeted}
      />,
    ]
  })
}

function ExtensionSurfaces({ buffers, paneId, activeBufferId, ...rest }: SurfaceListProps) {
  const pages = buffers.filter(isExtensionPage)
  if (pages.length === 0) return null
  return (
    <Suspense fallback={null}>
      <ExtensionPageSurfaces
        pages={pages}
        paneId={paneId}
        activeId={rest.editorViewHidden ? null : activeBufferId}
        showing={rest.showing}
      />
    </Suspense>
  )
}

function EditorPortalHost({
  paneId,
  shown,
  isActivePane,
  showing,
}: {
  paneId: string
  shown: ReturnType<typeof useShownBuffers>
  isActivePane: boolean
  showing: boolean
}) {
  const targetRef = useRef<HTMLDivElement>(null)
  useEditorPortal(paneId, targetRef, {
    hasEditor: shown.hasOpenEditorBuffer,
    activeEditorBufferId: shown.activeEditorBufferId,
    isActiveSurface: shown.isEditorTabActive && isActivePane,
    showing,
  })
  if (!shown.hasOpenEditorBuffer) return null
  return (
    <div
      ref={targetRef}
      {...sidebarSurfaceRoot(sidebarSurfaceOf(EDITOR))}
      className={SURFACE_CLASS}
      style={shown.isEditorTabActive ? undefined : HIDDEN_STYLE}
    />
  )
}

export function PaneEditorViewContent({
  paneId,
  wsId,
  editorTabIds,
  activeEditorTabId,
  editorViewHidden,
  isActivePane,
  showing,
  dropTargeted = false,
}: PaneEditorViewContentProps) {
  const shown = useShownBuffers({ editorTabIds, activeEditorTabId, editorViewHidden })
  const { activeBuffer, genericBuffer } = shown
  const list: SurfaceListProps = {
    buffers: shown.paneBuffers,
    paneId,
    activeBufferId: activeBuffer?.id ?? null,
    editorViewHidden,
    isActivePane,
    showing,
    dropTargeted,
  }

  return (
    <>
      {!activeBuffer && <NewTabView paneId={paneId} wsId={wsId} />}
      <TerminalSurfaces {...list} />
      <EditorPortalHost
        paneId={paneId}
        shown={shown}
        isActivePane={isActivePane}
        showing={showing}
      />
      <BrowserSurfaces {...list} />
      <ExtensionSurfaces {...list} />
      <Suspense fallback={null}>
        {genericBuffer && (
          <div
            {...sidebarSurfaceRoot(sidebarSurfaceOf(genericBuffer.type))}
            className={SURFACE_CLASS}
          >
            {renderPaneContent(genericBuffer, { isActivePane, paneId, wsId })}
          </div>
        )}
      </Suspense>
    </>
  )
}
