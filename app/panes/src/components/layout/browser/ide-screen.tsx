import { useStore } from 'zustand'
import { PaneEditorViewContent } from '@/features/panes/components/editor/pane-editor-view-content'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { usePaneChatWorkspaceId } from '@/features/panes/hooks/view/use-pane-workspace'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { useRegisteredWorkspaceStore } from '@/features/workspace/stores/hooks/use-workspace-store-by-id'
import { CaretLeftIcon, FolderSimpleIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { useScreenStore } from '@/features/window/stores/viewport/screen-store'
import { FilesScreen } from './files-screen'

const HEADER_ICON_SIZE = 20
const back = () => useScreenStore.getState().back()
const openFiles = () => useScreenStore.getState().setFilesOpen(true)
const closeFiles = () => useScreenStore.getState().setFilesOpen(false)

export function IdeScreen({ hidden }: { hidden: boolean }) {
  const pane = useStore(windowPaneStore, (s) => s.panes[s.activePaneId] ?? null)
  const wsId = usePaneChatWorkspaceId(pane)
  if (!pane?.chatId || !wsId) return null
  return <PaneIde key={pane.id} pane={pane} wsId={wsId} hidden={hidden} />
}

function ScreenHeader() {
  return (
    <header className="flex shrink-0 items-center justify-between border-b px-2 pt-[env(safe-area-inset-top)]">
      <Button variant="ghost" size="icon" aria-label="Back" onClick={back}>
        <CaretLeftIcon size={HEADER_ICON_SIZE} />
      </Button>
      <Button variant="ghost" size="icon" aria-label="Files" onClick={openFiles}>
        <FolderSimpleIcon size={HEADER_ICON_SIZE} />
      </Button>
    </header>
  )
}

function PaneIde({ pane, wsId, hidden }: { pane: PaneGroup; wsId: string; hidden: boolean }) {
  const store = useRegisteredWorkspaceStore(wsId)
  const filesOpen = useScreenStore((s) => s.filesOpen)
  return (
    <section
      aria-label="IDE"
      hidden={hidden}
      inert={hidden}
      className="fixed inset-0 z-40 flex flex-col bg-background pb-[env(safe-area-inset-bottom)]"
    >
      <WorkspaceStoreContext.Provider value={store}>
        <ScreenHeader />
        <div className="relative min-h-0 flex-1">
          {filesOpen && <FilesScreen onFileOpened={closeFiles} />}
          <PaneEditorViewContent
            paneId={pane.id}
            wsId={wsId}
            editorTabIds={pane.editorTabIds}
            activeEditorTabId={pane.activeEditorTabId}
            editorViewHidden={false}
            isActivePane={!hidden}
            showing={!hidden}
          />
        </div>
      </WorkspaceStoreContext.Provider>
    </section>
  )
}
