import { GearSixIcon, NotePencilIcon, XIcon } from '@phosphor-icons/react'
import { NativeReadoutView } from '@/components/layout/readout/native-readout-view'
import { SidebarProjectSwitcher } from '@/components/layout/sidebar-panel/sidebar-project-switcher'
import { RowMetricsContext, TOUCH_ROW_METRICS } from '@/components/sidebar/row/row-metrics'
import { Button } from '@/components/ui/button/button'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { SnapshotTree } from './snapshot-tree'

const ICON_SIZE = 20
const close = () => useMobileScreenStore.getState().setChatListOpen(false)

interface MobileChatListProps {
  snapshot: NativeSidebar
  send: (intent: NativeChromeIntent) => void
}

export function MobileChatList({ snapshot, send }: MobileChatListProps) {
  return (
    <RowMetricsContext value={TOUCH_ROW_METRICS}>
      <div className="fixed inset-0 z-30 flex flex-col bg-background pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]">
        <div className="flex shrink-0 justify-end px-2">
          <Button
            variant="ghost"
            size="icon"
            aria-label="New thread"
            onClick={() => send({ type: 'newThread' })}
          >
            <NotePencilIcon size={ICON_SIZE} />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Settings"
            onClick={() => send({ type: 'openSettings' })}
          >
            <GearSixIcon size={ICON_SIZE} />
          </Button>
          <Button variant="ghost" size="icon" aria-label="Close chat list" onClick={close}>
            <XIcon size={ICON_SIZE} />
          </Button>
        </div>
        <SidebarProjectSwitcher
          projects={snapshot.projects}
          activeProjectId={snapshot.activeProjectId ?? undefined}
          onSelectProject={(id) => send({ type: 'selectProject', id })}
          onRenameProject={(id, name) => send({ type: 'renameProject', id, name })}
          onOpenHostSettings={() => send({ type: 'openSettings' })}
        />
        <nav aria-label="Chats" className="min-h-0 flex-1 overflow-y-auto">
          <SnapshotTree
            rows={snapshot.rows}
            collapsed={snapshot.collapsed}
            onOpen={(id) => send({ type: 'selectRow', id })}
            onFold={(id) => send({ type: 'toggleFold', id })}
          />
        </nav>
        {snapshot.readout && (
          <NativeReadoutView readout={snapshot.readout} className="items-end px-4 text-right" />
        )}
      </div>
    </RowMetricsContext>
  )
}
