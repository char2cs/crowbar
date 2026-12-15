import '../monaco/monaco-environment'
import '../monaco/language-contributions'
import 'monaco-editor/min/vs/editor/editor.main.css'
import '../styles/monaco-editor.css'

import { useCallback, useEffect, useRef, type RefObject } from 'react'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useEditorStateStore } from '@/features/editor/stores/state-store'
import { useZoomStore } from '@/features/window/stores/zoom-store'
import type { EditorHost } from '@/features/editor/host/editor-host'
import { activeEditors } from '@/features/editor/lib/active-editor-context'
import { registerLspProviders } from '../lsp/monaco-lsp-providers'
import { EditorStylesheet } from './stylesheet'
import Breadcrumb, { type BreadcrumbProps } from './toolbar/breadcrumb'
import { usePaneEditorController } from '../hooks/use-pane-editor-controller'
import { usePaneEditorSatellites } from '../hooks/use-pane-editor-satellites'
import { useWorkspaceReadOnly } from '../hooks/use-workspace-read-only'
import {
  usePaneActiveBufferId,
  usePaneActiveWorkspaceId,
  usePaneDocumentSelector,
} from '../hooks/use-pane-active-buffer'
import { useCursorSync } from '../hooks/use-cursor-sync'
import { mountEditorPane } from '../lib/mount-editor-pane'
import type * as Monaco from 'monaco-editor'

registerLspProviders()

interface EditorSurfaceProps {
  paneId: string
  bufferId: string
  host: EditorHost
  isActiveSurface?: boolean
  showToolbar?: boolean
  className?: string
  breadcrumbProps?: BreadcrumbProps
}

function usePaneMounting(host: EditorHost, paneId: string, onSelectionRelease: () => void) {
  const { manager } = host
  const disposeRef = useRef<(() => void) | null>(null)
  const mountPane = useCallback(
    (container: HTMLElement) => {
      disposeRef.current = mountEditorPane({ manager, paneId, container, onSelectionRelease })
    },
    [manager, paneId, onSelectionRelease],
  )
  const unmountPane = useCallback(() => {
    disposeRef.current?.()
    disposeRef.current = null
    manager.unmountPane(paneId)
  }, [manager, paneId])
  return { mountPane, unmountPane }
}

interface ActiveViewKeyInput {
  paneId: string
  isActiveSurface: boolean
}

function useActiveViewKey({ paneId, isActiveSurface }: ActiveViewKeyInput) {
  const { setActiveEditorViewKey } = useEditorStateStore.use.actions()
  const activeBufferId = usePaneActiveBufferId(paneId)
  useEffect(() => {
    if (!isActiveSurface) return
    setActiveEditorViewKey(activeBufferId ? `${paneId}:${activeBufferId}` : null)
  }, [activeBufferId, isActiveSurface, paneId, setActiveEditorViewKey])
}

function useOpenFind(host: EditorHost, paneId: string) {
  const { manager } = host
  return useCallback(() => {
    const editor = manager.getRawEditor(paneId) as Monaco.editor.IStandaloneCodeEditor | null
    void editor?.getAction('actions.find')?.run()
  }, [manager, paneId])
}

function useSurfaceController(
  host: EditorHost,
  paneId: string,
  containerRef: RefObject<HTMLDivElement | null>,
) {
  const cursor = useCursorSync(host.manager, paneId)
  const { mountPane, unmountPane } = usePaneMounting(host, paneId, cursor.flush)
  const selectActiveBuffer = usePaneDocumentSelector(paneId)
  usePaneEditorController(paneId, containerRef, {
    store: windowPaneStore,
    selectActiveBuffer,
    manager: host.manager,
    registry: activeEditors,
    onDidOpen: (listener) => host.documents.onDidOpen(listener),
    mountPane,
    unmountPane,
    syncCursorAndSelection: cursor.schedule,
  })
}

export function EditorSurface({
  paneId,
  bufferId,
  host,
  isActiveSurface = true,
  showToolbar = true,
  className,
  breadcrumbProps,
}: EditorSurfaceProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const zoomLevel = useZoomStore.use.editorZoomLevel()
  useSurfaceController(host, paneId, containerRef)
  const readOnly = useWorkspaceReadOnly(usePaneActiveWorkspaceId(paneId))
  usePaneEditorSatellites(paneId, {
    registry: activeEditors,
    isActiveSurface,
    readOnly,
    scrollable: true,
  })
  useActiveViewKey({ paneId, isActiveSurface })
  const openFind = useOpenFind(host, paneId)
  return (
    <>
      <EditorStylesheet />
      <div className="absolute inset-0 flex flex-col overflow-hidden">
        {showToolbar && (
          <Breadcrumb
            {...breadcrumbProps}
            paneId={paneId}
            bufferId={bufferId}
            onFind={isActiveSurface ? openFind : undefined}
          />
        )}
        <div
          className={`editor-container relative min-h-0 flex-1 overflow-hidden ${className || ''}`}
          data-zoom-level={zoomLevel}
          data-selectable
          style={{ scrollbarWidth: 'none', msOverflowStyle: 'none' }}
        >
          <div className="absolute inset-0 bg-transparent">
            <div ref={containerRef} className="absolute inset-0" data-monaco-editor-scroll />
          </div>
        </div>
      </div>
    </>
  )
}
