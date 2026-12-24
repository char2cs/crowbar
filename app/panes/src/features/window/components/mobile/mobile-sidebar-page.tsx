import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { SidebarProjectSwitcher } from '@/components/layout/sidebar-panel/sidebar-project-switcher'
import { SidebarRow } from '@/components/sidebar/row/sidebar-row'
import { RowMetricsContext, TOUCH_ROW_METRICS } from '@/components/sidebar/row/row-metrics'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/sidebar-row'
import { HostViewsContext } from '@/features/hosts/hooks/use-host-status'
import type { PageIntent } from '@/features/window/native-chrome/chrome/page-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import { cn } from '@/lib/styling/class-names'
import { NativeReadoutView } from '@/components/layout/readout/native-readout-view'
import { postToShell, receiveShellSnapshots } from '@/lib/shell/shell-page-bridge'
import { useSurfaceThemeColor } from '@/features/window/hooks/use-surface-theme-color'
import { DraggableRow } from '@/features/window/row-drag/draggable-row'
import { RowDragScope } from '@/features/window/row-drag/row-drag-scope'
import { SnapshotTree } from './tree/snapshot-tree'

const CHANNEL = 'sidebar'
const CLEAR_FLOATING_BUTTONS_PB = 'pb-[calc(env(safe-area-inset-bottom)+84px)]'

const selectRow = (id: string) => postToShell<PageIntent>(CHANNEL, { type: 'selectRow', id })
const toggleFold = (id: string) => postToShell<PageIntent>(CHANNEL, { type: 'toggleFold', id })
const selectProject = (id: string) =>
  postToShell<PageIntent>(CHANNEL, { type: 'selectProject', id })
const renameProject = (id: string, name: string) =>
  postToShell<PageIntent>(CHANNEL, { type: 'renameProject', id, name })
const openSettings = () => postToShell<PageIntent>(CHANNEL, { type: 'openSettings' })

const draggableRow = (id: string, row: ReactNode) => <DraggableRow id={id}>{row}</DraggableRow>

function showRowMenu(rowId: string, node: HTMLElement, actions: NativeSidebar['actions']) {
  const { x, y, width, height } = node.getBoundingClientRect()
  postToShell<PageIntent>(CHANNEL, {
    type: 'rowMenu',
    rowId,
    rect: { x, y, width, height },
    actions: actions[rowId] ?? [],
  })
}

export function MobileSidebarPage() {
  useSurfaceThemeColor()
  const [snapshot, setSnapshot] = useState<NativeSidebar | null>(null)
  useEffect(() => receiveShellSnapshots<NativeSidebar>(CHANNEL, setSnapshot), [])

  return (
    <div className="relative flex h-dvh flex-col overflow-hidden bg-chrome-bg pt-[env(safe-area-inset-top)] text-foreground">
      {snapshot && <SnapshotBody snapshot={snapshot} />}
      {snapshot?.readout && (
        <NativeReadoutView
          readout={snapshot.readout}
          className="absolute right-4 bottom-1 items-end text-right"
        />
      )}
    </div>
  )
}

function SnapshotBody({ snapshot }: { snapshot: NativeSidebar }) {
  const hostViews = useMemo(
    () => new Map(snapshot.hosts.map((h) => [h.id, { name: h.name, state: h.state }])),
    [snapshot.hosts],
  )
  const running = useMemo(() => {
    const byId = new Map(snapshot.rows.map((r) => [r.id, r]))
    return snapshot.active.flatMap(({ id }) => byId.get(id) ?? [])
  }, [snapshot.rows, snapshot.active])
  return (
    <HostViewsContext value={hostViews}>
      <RowMetricsContext value={TOUCH_ROW_METRICS}>
        <SidebarProjectSwitcher
          projects={snapshot.projects}
          activeProjectId={snapshot.activeProjectId ?? undefined}
          onSelectProject={selectProject}
          onRenameProject={renameProject}
          onOpenHostSettings={openSettings}
        />
        <DraggableTree snapshot={snapshot} running={running} />
      </RowMetricsContext>
    </HostViewsContext>
  )
}

function DraggableTree({
  snapshot,
  running,
}: {
  snapshot: NativeSidebar
  running: SidebarRowType[]
}) {
  const navClassName = cn(
    'min-h-0 flex-1 overflow-y-auto select-none [-webkit-touch-callout:none]',
    CLEAR_FLOATING_BUTTONS_PB,
    running.length > 0 && 'pb-0',
  )
  return (
    <RowDragScope
      drop={snapshot.drop}
      overlay={(id) => <DragOverlayRow rows={snapshot.rows} id={id} />}
      onMenu={(id, node) => showRowMenu(id, node, snapshot.actions)}
    >
      <nav aria-label="Chats" className={navClassName}>
        <SnapshotTree
          rows={snapshot.rows}
          collapsed={snapshot.collapsed}
          onOpen={selectRow}
          onFold={toggleFold}
          wrapRow={draggableRow}
        />
      </nav>
      <ActiveSection running={running} />
    </RowDragScope>
  )
}

function ActiveSection({ running }: { running: SidebarRowType[] }) {
  if (running.length === 0) return null
  return (
    <section
      aria-label="Active"
      className={cn(
        'flex max-h-[40%] shrink-0 flex-col select-none [-webkit-touch-callout:none]',
        CLEAR_FLOATING_BUTTONS_PB,
      )}
    >
      <div
        role="separator"
        className="pointer-events-none my-1 flex shrink-0 items-center gap-2 px-3 text-[length:calc(10px*var(--app-ui-scale))] font-medium uppercase tracking-wider text-muted-foreground"
      >
        <span className="wavy-rule" />
        <span className="tabular-nums">Active · {running.length}</span>
        <span className="wavy-rule" />
      </div>
      <div className="min-h-0 overflow-y-auto">
        {running.map((row) => (
          <DraggableRow key={row.id} id={row.id} menuOnly>
            <SidebarRow row={row} onOpen={selectRow} hasViewIdle />
          </DraggableRow>
        ))}
      </div>
    </section>
  )
}

function DragOverlayRow({ rows, id }: { rows: SidebarRowType[]; id: string }) {
  const row = rows.find((r) => r.id === id)
  return row ? (
    <div aria-hidden>
      <SidebarRow row={row} onOpen={selectRow} />
    </div>
  ) : null
}
