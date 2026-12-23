import { useEffect, useMemo, useRef, type RefObject } from 'react'
import { useStore } from 'zustand'
import { useFileTreeStore } from '@/features/file-explorer/file-explorer-tree-store'
import { fetchFileTree, findNode, mergeChildren } from '@/features/files/file-tree-api'
import { refreshDirectory } from '@/features/file-explorer/file-tree-handlers'
import {
  reconcileWorkspaceDocuments,
  syncBufferWithDisk,
} from '@/features/workspace/lib/external-buffer-sync'
import { workspaceRef } from '@/lib/api/document/documents'
import { holdScope, onSignal, watchScope } from '@/core/stream/stream'
import { report, reportBackground } from '@/lib/errors/report'
import { useResolvedHost } from '@/lib/host/host-resolve'
import { useWorkspaceStore } from '../registry/workspace-context'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { isNotFoundError } from '@/lib/errors/problem/api-error'
import type { WorkspaceFileTreeOptions } from '@/features/workspace/types/workspace-file-tree-options'
import type { WorkspaceStore } from '@/features/workspace/stores/workspace-store'
import type { AppFile } from '@/features/file-system/app-file'
import type { Problem } from '@/lib/errors/problem/problem'

const IDLE = 'idle'
const LOADING = 'loading'
const READY = 'ready'
const FAILED = 'failed'

interface FileTreeSession {
  store: WorkspaceStore
  wsId: string
  syncs: RefObject<number>
  loadingDirs: RefObject<Set<string>>
}

interface FileChangeEvent {
  type?: string
  path?: string
  newPath?: string
}

function parentDir(path: string): string {
  const idx = path.lastIndexOf('/')
  return idx === -1 ? '' : path.slice(0, idx)
}

function isStructuralChange(type: string | undefined): boolean {
  return type === 'created' || type === 'deleted' || type === 'renamed'
}

function reconcileDocuments(wsId: string): void {
  void reconcileWorkspaceDocuments(wsId).catch((err: unknown) =>
    reportBackground(err, { action: 'Check open files against disk' }),
  )
}

function loadedDirs(files: AppFile[]): string[] {
  return files.flatMap((node) =>
    node.isDir && node.children ? [node.path, ...loadedDirs(node.children)] : [],
  )
}

function relistLoadedTree(wsId: string, store: WorkspaceStore): void {
  void refreshDirectory(wsId, store)
  for (const path of loadedDirs(store.getState().files)) void refreshDirectory(wsId, store, path)
}

function onTreeSynced({ store, wsId, syncs }: FileTreeSession) {
  syncs.current++
  if (store.getState().fileTreeStatus !== READY) return
  relistLoadedTree(wsId, store)
  reconcileDocuments(wsId)
}

function onTreeRefused(scope: string, problem: Problem | undefined) {
  const failure = new UserFacingError(problem?.message ?? `${scope} was refused`)
  reportBackground(failure, { action: 'Follow the file tree' })
}

function onFileChange(store: WorkspaceStore, wsId: string, evt: FileChangeEvent | undefined) {
  if (!evt?.path) return
  if (evt.type === 'modified' || evt.type === 'created') {
    void syncBufferWithDisk(workspaceRef(wsId, evt.path))
  }
  if (!isStructuralChange(evt.type)) return
  void refreshDirectory(wsId, store, parentDir(evt.path))
  if (evt.newPath) void refreshDirectory(wsId, store, parentDir(evt.newPath))
}

function followFileTree(session: FileTreeSession, hostId: string): () => void {
  const { store, wsId } = session
  const scope = `files:${wsId}`
  const stopWatch = watchScope(hostId, scope, {
    synced: () => onTreeSynced(session),
    refused: (problem) => onTreeRefused(scope, problem),
  })
  const stopSignals = onSignal<FileChangeEvent>(hostId, scope, 'file_change', (evt) =>
    onFileChange(store, wsId, evt),
  )
  const release = holdScope(hostId, scope)
  return () => {
    release()
    stopSignals()
    stopWatch()
  }
}

function onTreeLoaded({ store, wsId, syncs }: FileTreeSession, root: AppFile[], seen: number) {
  if (store.getState().fileTreeStatus !== LOADING) return
  store.setState({ files: root, fileTreeStatus: READY })
  if (syncs.current !== seen) void refreshDirectory(wsId, store)
  reconcileDocuments(wsId)
}

function onTreeLoadFailed(store: WorkspaceStore, err: unknown) {
  store.getState().fileTreeActions.setFileTreeStatus(FAILED)
  report(err, { action: 'Load the file tree' })
}

function loadFileTree(session: FileTreeSession) {
  const { store, wsId, syncs } = session
  const { fileTreeStatus, fileTreeActions } = store.getState()
  if (fileTreeStatus === LOADING || fileTreeStatus === READY) return
  fileTreeActions.setFileTreeStatus(LOADING)
  const seen = syncs.current
  void fetchFileTree(wsId).then(
    (root) => onTreeLoaded(session, root, seen),
    (err: unknown) => onTreeLoadFailed(store, err),
  )
}

function onChildrenFailed(wsId: string, path: string, err: unknown) {
  if (isNotFoundError(err)) return useFileTreeStore.getState().collapsePath(wsId, path)
  report(err, { action: 'Load the folder' })
}

function loadChildren({ store, wsId, loadingDirs }: FileTreeSession, path: string) {
  loadingDirs.current.add(path)
  void fetchFileTree(wsId, path)
    .then((children) => {
      const { files: current, fileTreeActions } = store.getState()
      fileTreeActions.setFiles(mergeChildren(current, path, children))
    })
    .catch((err: unknown) => onChildrenFailed(wsId, path, err))
    .finally(() => loadingDirs.current.delete(path))
}

function needsChildren({ loadingDirs }: FileTreeSession, files: AppFile[], path: string) {
  const node = findNode(files, path)
  return !!node?.isDir && node.children === undefined && !loadingDirs.current.has(path)
}

function loadExpandedDirs(
  session: FileTreeSession,
  expandedPaths: ReadonlySet<string> | undefined,
  files: AppFile[],
) {
  for (const path of expandedPaths ?? []) {
    if (needsChildren(session, files, path)) loadChildren(session, path)
  }
}

export function useWorkspaceFileTree({ wsId, active, chatScopeReady }: WorkspaceFileTreeOptions) {
  const store = useWorkspaceStore()
  const hostId = useResolvedHost({ wsId })
  const addressable = hostId !== null && chatScopeReady
  const status = useStore(store, (s) => s.fileTreeStatus)
  const files = useStore(store, (s) => s.files)
  const expandedPaths = useFileTreeStore((state) => state.expandedPathsByWorkspace[wsId])
  const loadingDirs = useRef<Set<string>>(new Set())
  const syncs = useRef(0)
  const session = useMemo(() => ({ store, wsId, syncs, loadingDirs }), [store, wsId])
  const wanted = addressable && (active || status !== IDLE)

  useEffect(
    () => (wanted && hostId ? followFileTree(session, hostId) : undefined),
    [session, wanted, hostId],
  )
  useEffect(() => {
    if (active && addressable) loadFileTree(session)
  }, [session, active, addressable])
  useEffect(() => {
    if (addressable) loadExpandedDirs(session, expandedPaths, files)
  }, [session, expandedPaths, files, addressable])
}
