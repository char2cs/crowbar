import '../monaco/monaco-environment'
import '../monaco/language/language-contributions'
import 'monaco-editor/min/vs/editor/editor.main.css'
import './monaco-editor.css'

import { useCallback, useEffect, useRef, type RefObject } from 'react'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useEditorStateStore } from '@/features/editor/stores/state-store'
import { useZoomStore } from '@/features/window/stores/viewport/zoom-store'
import type { EditorHost } from '@/features/editor/host/editor-host'
import { activeEditors } from '@/features/editor/lib/active-editor/active-editor-registry'
import { registerLspProviders } from '../lsp/provider/monaco-lsp-providers'
import { EditorStylesheet } from './editor-stylesheet'
import Breadcrumb from './toolbar/breadcrumb/breadcrumb'
import type { BreadcrumbProps } from './toolbar/breadcrumb/breadcrumb-props'
import { usePaneEditorController } from '../hooks/controller/use-pane-editor-controller'
import { usePaneEditorSatellites } from '../hooks/controller/use-pane-editor-satellites'
import { useReadOnlyReason } from '../hooks/appearance/use-read-only-reason'
import {
  usePaneActiveBufferId,
  usePaneDocumentSelector,
} from '../hooks/controller/use-pane-active-buffer'
import { useCursorSync } from '../hooks/use-cursor-sync'
import { mountEditorPane } from '../lib/pane/mount-editor-pane'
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

function useSurfaceSatellites({
  paneId,
  bufferId,
  isActiveSurface,
}: ActiveViewKeyInput & { bufferId: string }) {
  const wsId = useStore(
    windowPaneStore,
    (s) => s.buffers.find((b) => b.id === bufferId)?.workspaceId,
  )
  const readOnly = useReadOnlyReason(wsId) !== null
  usePaneEditorSatellites(paneId, {
    registry: activeEditors,
    isActiveSurface,
    readOnly,
    scrollable: true,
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
  useSurfaceSatellites({ paneId, bufferId, isActiveSurface })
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
