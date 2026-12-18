import { useEffect, useMemo, useState } from 'react'
import { SidebarProjectSwitcher } from '@/components/layout/sidebar-panel/sidebar-project-switcher'
import { SidebarRow } from '@/components/sidebar/row/sidebar-row'
import { compareSidebarRows } from '@/components/sidebar/row/drag/row-order'
import {
  RowMetricsContext,
  TOUCH_ROW_METRICS,
  rowIndent,
} from '@/components/sidebar/row/row-metrics'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'
import { HostViewsContext } from '@/features/hosts/hooks/use-host-status'
import type { PageIntent } from '@/features/window/native-chrome/types/chrome/page-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/types/screen/native-sidebar'
import { cn } from '@/lib/styling/class-names'
import { NativeReadoutView } from '@/components/layout/readout/native-readout-view'
import { postToShell, receiveShellSnapshots } from '@/lib/bridge/shell-page-bridge'
import { useSurfaceThemeColor } from '@/features/window/hooks/use-surface-theme-color'

const CLEAR_FLOATING_BUTTONS_PB = 'pb-[calc(env(safe-area-inset-bottom)+84px)]'

const selectRow = (id: string) => postToShell<PageIntent>('sidebar', { type: 'selectRow', id })
const toggleFold = (id: string) => postToShell<PageIntent>('sidebar', { type: 'toggleFold', id })
const selectProject = (id: string) =>
  postToShell<PageIntent>('sidebar', { type: 'selectProject', id })
const openSettings = () => postToShell<PageIntent>('sidebar', { type: 'openSettings' })

function childrenByParent(rows: readonly SidebarRowType[]) {
  const ids = new Set(rows.map((r) => r.id))
  const byParent = new Map<string | null, SidebarRowType[]>()
  for (const row of rows) {
    const parentId = row.parentId !== null && ids.has(row.parentId) ? row.parentId : null
    byParent.set(parentId, [...(byParent.get(parentId) ?? []), row])
  }
  for (const siblings of byParent.values()) siblings.sort(compareSidebarRows)
  return byParent
}

export function MobileSidebarPage() {
  useSurfaceThemeColor()
  const [snapshot, setSnapshot] = useState<NativeSidebar | null>(null)
  useEffect(() => receiveShellSnapshots<NativeSidebar>('sidebar', setSnapshot), [])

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
  const navClassName = cn(
    'min-h-0 flex-1 overflow-y-auto select-none [-webkit-touch-callout:none]',
    CLEAR_FLOATING_BUTTONS_PB,
    running.length > 0 && 'pb-0',
  )

  return (
    <HostViewsContext value={hostViews}>
      <RowMetricsContext value={TOUCH_ROW_METRICS}>
        <SidebarProjectSwitcher
          projects={snapshot.projects}
          activeProjectId={snapshot.activeProjectId ?? undefined}
          onSelectProject={selectProject}
          onOpenHostSettings={openSettings}
        />
        <nav aria-label="Chats" className={navClassName}>
          <SnapshotTree rows={snapshot.rows} collapsed={snapshot.collapsed} />
        </nav>
        <ActiveSection running={running} />
      </RowMetricsContext>
    </HostViewsContext>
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
        className="pointer-events-none my-1 flex shrink-0 items-center gap-2 px-3 text-[10px] font-medium uppercase tracking-wider text-muted-foreground"
      >
        <span className="wavy-rule" />
        <span className="tabular-nums">Active · {running.length}</span>
        <span className="wavy-rule" />
      </div>
      <div className="min-h-0 overflow-y-auto">
        {running.map((row) => (
          <SidebarRow key={row.id} row={row} onOpen={selectRow} hasViewIdle />
        ))}
      </div>
    </section>
  )
}

function SnapshotTree({ rows, collapsed }: { rows: SidebarRowType[]; collapsed: string[] }) {
  const byParent = childrenByParent(rows)
  const folded = new Set(collapsed)
  const renderRow = (row: SidebarRowType, depth: number) => {
    const isFolder = row.kind === 'folder'
    const isFolded = folded.has(row.id)
    return (
      <div key={row.id}>
        <div style={{ marginInlineStart: rowIndent(depth, TOUCH_ROW_METRICS) }}>
          <SidebarRow
            row={row}
            onOpen={isFolder ? toggleFold : selectRow}
            folded={isFolder ? isFolded : undefined}
            hasViewIdle
          />
        </div>
        {!isFolded && (byParent.get(row.id) ?? []).map((child) => renderRow(child, depth + 1))}
      </div>
    )
  }
  return <>{(byParent.get(null) ?? []).map((row) => renderRow(row, 0))}</>
}
