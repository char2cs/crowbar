import type { ReactNode } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { GearSixIcon, NotePencilIcon, XIcon } from '@phosphor-icons/react'
import { handleCreateHomeThread } from '@/components/layout/action/home-actions'
import { openHomeChat } from '@/components/layout/action/open-actions'
import { BuildReadout } from '@/components/layout/readout/build-readout'
import { SidebarProjectSwitcher } from '@/components/layout/sidebar-panel/sidebar-project-switcher'
import { RowMetricsContext, TOUCH_ROW_METRICS } from '@/components/sidebar/row/row-metrics'
import { Button } from '@/components/ui/button/button'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { useSpaceList } from '@/features/window/space-rows/use-space-list'
import { useSidebarUiStore } from '@/features/window/stores/sidebar-ui-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { useScreenStore } from '@/features/window/stores/viewport/screen-store'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { ThreadTree } from './thread-tree'

const ICON_SIZE = 20

interface ThreadListProps {
  spaceId: string | undefined
  projects: HostedSpace[]
  onSelectProject: (projectId: string) => void
}

interface HeaderButtonProps {
  label: string
  icon: ReactNode
  onClick: () => void
}

function close(): void {
  useScreenStore.getState().setChatListOpen(false)
}

function openSettings(): void {
  close()
  useUIState.getState().openSettingsDialog()
}

function toggleFold(id: string): void {
  useSidebarUiStore.getState().toggleFold(id)
}

function HeaderButton({ label, icon, onClick }: HeaderButtonProps) {
  return (
    <Button variant="ghost" size="icon" aria-label={label} onClick={onClick}>
      {icon}
    </Button>
  )
}

function ListActions({ onNewThread }: { onNewThread: () => void }) {
  return (
    <div className="flex shrink-0 justify-end px-2">
      <HeaderButton
        label="New thread"
        icon={<NotePencilIcon size={ICON_SIZE} />}
        onClick={onNewThread}
      />
      <HeaderButton
        label="Settings"
        icon={<GearSixIcon size={ICON_SIZE} />}
        onClick={openSettings}
      />
      <HeaderButton label="Close chat list" icon={<XIcon size={ICON_SIZE} />} onClick={close} />
    </div>
  )
}

function useThreadActions(spaceId: string | undefined) {
  const navigate = useNavigate()
  const openThread = (threadId: string) => {
    if (!spaceId) return
    close()
    void openHomeChat(spaceId, spaceId, threadId, navigate)
  }
  const newThread = () => {
    if (!spaceId) return
    close()
    void handleCreateHomeThread(spaceId, spaceId, navigate)
  }
  return { openThread, newThread }
}

export function ThreadList({ spaceId, projects, onSelectProject }: ThreadListProps) {
  const hostId = projects.find((project) => project.id === spaceId)?.hostId ?? LOCAL_HOST_ID
  const rows = useSpaceList(spaceId ?? null, hostId)
  const collapsed = useSidebarUiStore((s) => s.collapsed)
  const { openThread, newThread } = useThreadActions(spaceId)
  return (
    <RowMetricsContext value={TOUCH_ROW_METRICS}>
      <div className="fixed inset-0 z-30 flex flex-col bg-background pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]">
        <ListActions onNewThread={newThread} />
        <SidebarProjectSwitcher
          projects={projects}
          activeProjectId={spaceId}
          onSelectProject={onSelectProject}
        />
        <nav aria-label="Chats" className="min-h-0 flex-1 overflow-y-auto">
          <ThreadTree rows={rows} collapsed={collapsed} onOpen={openThread} onFold={toggleFold} />
        </nav>
        <BuildReadout className="static min-h-0 w-full max-w-none items-end px-4 text-right" />
      </div>
    </RowMetricsContext>
  )
}
