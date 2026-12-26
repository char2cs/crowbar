import type { ReactNode } from 'react'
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

interface HeaderButtonProps {
  label: string
  icon: ReactNode
  onClick: () => void
}

function HeaderButton({ label, icon, onClick }: HeaderButtonProps) {
  return (
    <Button variant="ghost" size="icon" aria-label={label} onClick={onClick}>
      {icon}
    </Button>
  )
}

function ListActions({ send }: Pick<MobileChatListProps, 'send'>) {
  return (
    <div className="flex shrink-0 justify-end px-2">
      <HeaderButton
        label="New thread"
        icon={<NotePencilIcon size={ICON_SIZE} />}
        onClick={() => send({ type: 'newThread' })}
      />
      <HeaderButton
        label="Settings"
        icon={<GearSixIcon size={ICON_SIZE} />}
        onClick={() => send({ type: 'openSettings' })}
      />
      <HeaderButton label="Close chat list" icon={<XIcon size={ICON_SIZE} />} onClick={close} />
    </div>
  )
}

export function MobileChatList({ snapshot, send }: MobileChatListProps) {
  return (
    <RowMetricsContext value={TOUCH_ROW_METRICS}>
      <div className="fixed inset-0 z-30 flex flex-col bg-background pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]">
        <ListActions send={send} />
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
