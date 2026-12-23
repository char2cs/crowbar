import { useStore } from 'zustand'
import { PaneEditorViewContent } from '@/features/panes/components/editor/pane-editor-view-content'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { usePaneChatWorkspaceId } from '@/features/panes/hooks/view/use-pane-workspace'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { useRegisteredWorkspaceStore } from '@/features/workspace/stores/hooks/use-workspace-store-by-id'
import { CaretLeftIcon, FolderSimpleIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { hasNativeChrome } from '@/features/window/native-chrome/native-chrome-bridge'
import { MobileFilesScreen } from './mobile-files-screen'
import { useNativeFiles } from '@/features/window/hooks/use-native-files'
import { useNativeTabs } from '@/features/window/hooks/use-native-tabs'

const NATIVE_CHROME = hasNativeChrome()

const HEADER_ICON_SIZE = 20
const back = () => useMobileScreenStore.getState().back()
const openFiles = () => useMobileScreenStore.getState().setFilesOpen(true)
const closeFiles = () => useMobileScreenStore.getState().setFilesOpen(false)

export function MobileIdeScreen({ hidden }: { hidden: boolean }) {
  const pane = useStore(windowPaneStore, (s) => s.panes[s.activePaneId] ?? null)
  const wsId = usePaneChatWorkspaceId(pane)
  if (!pane?.chatId || !wsId) return null
  return <PaneIde key={pane.id} pane={pane} wsId={wsId} chatId={pane.chatId} hidden={hidden} />
}

function BrowserChromeHeader() {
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

function PaneIde({
  pane,
  wsId,
  chatId,
  hidden,
}: {
  pane: PaneGroup
  wsId: string
  chatId: string
  hidden: boolean
}) {
  const store = useRegisteredWorkspaceStore(wsId)
  const filesOpen = useMobileScreenStore((s) => s.filesOpen)
  return (
    <section
      aria-label="IDE"
      hidden={hidden}
      inert={hidden}
      className="fixed inset-0 z-40 flex flex-col bg-background pb-[env(safe-area-inset-bottom)]"
    >
      <WorkspaceStoreContext.Provider value={store}>
        {NATIVE_CHROME ? (
          <NativeIdeFeed paneId={pane.id} wsId={wsId} chatId={chatId} />
        ) : (
          <BrowserChromeHeader />
        )}
        <div
          className="relative min-h-0 flex-1 data-[native=true]:mt-[calc(env(safe-area-inset-top)+44px)]"
          data-native={NATIVE_CHROME}
        >
          {!NATIVE_CHROME && filesOpen && <MobileFilesScreen onFileOpened={closeFiles} />}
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

function NativeIdeFeed({ paneId, wsId, chatId }: { paneId: string; wsId: string; chatId: string }) {
  useNativeTabs(paneId, wsId)
  useNativeFiles(wsId, chatId)
  return null
}
