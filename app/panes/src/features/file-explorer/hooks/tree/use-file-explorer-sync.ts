import { useMemo, useEffect } from 'react'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { getExplorerTargetPath } from '@/features/file-explorer/lib/menu/explorer-target-path'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

interface UseFileExplorerSyncOptions {
  activePath?: string
  updateActivePath?: (path: string) => void
}

const EMPTY_BUFFERS: PaneContent[] = []

function nextActivePath(
  explorerTargetPath: string | undefined,
  activePath: string | undefined,
): string | null {
  if (!explorerTargetPath) return activePath ? '' : null
  return explorerTargetPath === activePath ? null : explorerTargetPath
}

export function useFileExplorerSync({ activePath, updateActivePath }: UseFileExplorerSyncOptions) {
  const buffers = useStore(windowPaneStore, (s) => s.buffers) ?? EMPTY_BUFFERS
  const activeBufferId = useStore(
    windowPaneStore,
    (s) => s.paneActions.getActivePane()?.activeEditorTabId ?? null,
  )

  const activeBuffer = useMemo(
    () => buffers.find((buffer) => buffer.id === activeBufferId) || null,
    [buffers, activeBufferId],
  )

  const explorerTargetPath = useMemo(() => getExplorerTargetPath(activeBuffer), [activeBuffer])

  useEffect(() => {
    const next = nextActivePath(explorerTargetPath, activePath)
    if (next !== null) updateActivePath?.(next)
  }, [activePath, explorerTargetPath, updateActivePath])
}
