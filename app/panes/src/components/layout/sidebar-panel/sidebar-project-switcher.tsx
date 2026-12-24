import { memo, useState, type ReactNode } from 'react'
import { PlusIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { InlineRenameInput } from '@/components/sidebar/row/inline-rename-input'
import { performRenameProject } from '@/components/sidebar/row/row-actions'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { HostStatusIcon } from '@/features/hosts/components/status/host-status-icon'
import { HostStatusDot } from '@/features/hosts/components/status/host-status-dot'
import { useHostView } from '@/features/hosts/hooks/use-host-status'
import { hostDotLabel, hostTone, hostToneText } from '@/features/hosts/lib/probe/host-tone'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { useRowMetrics, scaledByUiFont } from '@/components/sidebar/row/row-metrics'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { cn } from '@/lib/styling/class-names'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { EditableProjectIcon } from '../project-icon/editable-project-icon'
import { ProjectIconMark } from '../project-icon/project-icon-mark'

const ADD_ICON_SIZE = 16
const TITLE_LEADING_PX = 6

const TILE = 'flex size-7 shrink-0 items-center justify-center rounded-[8px]'

const PROJECT_NAME_TEXT =
  'font-heading text-[length:calc(19px*var(--app-ui-scale))] leading-[calc(24px*var(--app-ui-scale))] font-normal tracking-tight'

const HOST_LINE =
  'flex min-w-0 max-w-full cursor-pointer items-center gap-1 self-start rounded-sm text-[length:calc(10px*var(--app-ui-scale))]/[calc(12px*var(--app-ui-scale))] ' +
  'outline-none focus-visible:ring-1 focus-visible:ring-ring'

function ProjectHostLine({ hostId, onOpen }: { hostId: string; onOpen: () => void }) {
  const { name, state } = useHostView(hostId)
  const stateWord = hostDotLabel(state)
  const online = hostTone(state) === 'online'
  const label = `Host settings: ${name === undefined ? '' : `${name}, `}${stateWord}`
  const text = name === undefined ? stateWord : online ? name : `${name} · ${stateWord}`
  const tone = online
    ? { className: cn(HOST_LINE, 'text-muted-foreground hover:text-foreground') }
    : hostToneText(state, HOST_LINE)

  return (
    <WithTooltip
      content={label}
      trigger={
        <button
          type="button"
          data-control="host-settings"
          {...tone}
          aria-label={label}
          onClick={onOpen}
        >
          <HostStatusIcon
            hostId={hostId}
            state={state}
            weight="bold"
            showTitle={false}
            className="size-3"
          />
          <span className="truncate">{text}</span>
        </button>
      }
    />
  )
}

interface SidebarProjectSwitcherProps {
  projects: HostedSpace[]
  activeProjectId?: string
  onSelectProject: (id: string) => void
  onAddProject?: () => void
  onOpenHostSettings?: () => void
  onRenameProject?: (id: string, name: string) => void
}

const openHostSettings = () => useUIState.getState().openSettingsDialog('hosts')

function useHeaderScale() {
  const metrics = useRowMetrics()
  if (!metrics) return null
  const tile = { width: metrics.projectTile, height: metrics.projectTile }
  const titleLineHeight = scaledByUiFont(metrics.projectTitleSize + TITLE_LEADING_PX)
  return {
    tile,
    bar: { height: metrics.projectHeight },
    name: { fontSize: scaledByUiFont(metrics.projectTitleSize), lineHeight: titleLineHeight },
  }
}

function ProjectMark({
  label,
  onSelect,
  children,
}: {
  label: string
  onSelect: () => void
  children: ReactNode
}) {
  const scale = useHeaderScale()
  return (
    <Button
      style={scale?.tile}
      onClick={onSelect}
      variant="ghost"
      size="icon-sm"
      data-testid="space-mark"
      className={cn(TILE, 'group/mark p-0 hover:bg-sidebar-element-hover')}
      tooltip={label}
      tooltipSide="bottom"
      aria-label={label}
    >
      {children}
    </Button>
  )
}

function MarkIcon({ project }: { project: HostedSpace }) {
  return (
    <span className="flex opacity-80 group-hover/mark:opacity-100">
      <ProjectIconMark project={project} size="lg" />
    </span>
  )
}

function RemoteProjectMark({
  project,
  onSelect,
}: {
  project: HostedSpace
  onSelect: (id: string) => void
}) {
  const { name, state } = useHostView(project.hostId)
  const host = `${name === undefined ? '' : `${name} `}${hostDotLabel(state)}`
  return (
    <ProjectMark label={`${project.name}, ${host}`} onSelect={() => onSelect(project.id)}>
      <HostStatusDot hostId={project.hostId} state={state}>
        <MarkIcon project={project} />
      </HostStatusDot>
    </ProjectMark>
  )
}

function ActiveProject({
  project,
  onOpenHostSettings,
  onRenameProject,
}: {
  project: HostedSpace
  onOpenHostSettings: () => void
  onRenameProject: (id: string, name: string) => void
}) {
  const [renaming, setRenaming] = useState(false)
  const scale = useHeaderScale()
  const confirmRename = (name: string) => {
    setRenaming(false)
    if (name !== project.name) onRenameProject(project.id, name)
  }
  return (
    <>
      <span className={cn(TILE, '-ml-1')} style={scale?.tile}>
        <EditableProjectIcon project={project} size={scale ? 'xl' : 'lg'} />
      </span>
      <div className="flex min-w-0 flex-1 flex-col">
        {renaming ? (
          <InlineRenameInput
            defaultValue={project.name}
            className={PROJECT_NAME_TEXT}
            onConfirm={confirmRename}
            onCancel={() => setRenaming(false)}
          />
        ) : (
          <span
            data-testid="active-project-name"
            style={scale?.name}
            className={cn('min-w-0 truncate', PROJECT_NAME_TEXT)}
            onDoubleClick={() => setRenaming(true)}
          >
            {project.name}
          </span>
        )}
        {project.hostId !== LOCAL_HOST.id && (
          <ProjectHostLine hostId={project.hostId} onOpen={onOpenHostSettings} />
        )}
      </div>
    </>
  )
}

function AddProjectButton({ onAdd, revealOnHover }: { onAdd: () => void; revealOnHover: boolean }) {
  return (
    <Button
      onClick={onAdd}
      variant="ghost"
      size="icon-sm"
      data-reveal={revealOnHover ? 'hover' : undefined}
      className={cn(
        TILE,
        'p-0 text-muted-foreground hover:bg-sidebar-element-hover',
        'transition-[width,margin,opacity] duration-150 motion-reduce:transition-none',
        'data-[reveal=hover]:-ml-2 data-[reveal=hover]:border-0 data-[reveal=hover]:w-0 data-[reveal=hover]:overflow-hidden data-[reveal=hover]:opacity-0',
        'data-[reveal=hover]:group-hover/switcher:ml-0 data-[reveal=hover]:group-hover/switcher:border data-[reveal=hover]:group-hover/switcher:w-7 data-[reveal=hover]:group-hover/switcher:opacity-100',
        'data-[reveal=hover]:group-focus-within/switcher:ml-0 data-[reveal=hover]:group-focus-within/switcher:border data-[reveal=hover]:group-focus-within/switcher:w-7 data-[reveal=hover]:group-focus-within/switcher:opacity-100',
        'data-[reveal=hover]:pointer-coarse:ml-0 data-[reveal=hover]:pointer-coarse:border data-[reveal=hover]:pointer-coarse:w-7 data-[reveal=hover]:pointer-coarse:opacity-100',
      )}
      tooltip="Add space"
      tooltipSide="bottom"
      aria-label="Add space"
    >
      <PlusIcon size={ADD_ICON_SIZE} />
    </Button>
  )
}

function OtherProjectMark({
  project,
  onSelect,
}: {
  project: HostedSpace
  onSelect: (id: string) => void
}) {
  if (project.hostId !== LOCAL_HOST.id)
    return <RemoteProjectMark project={project} onSelect={onSelect} />
  return (
    <ProjectMark label={project.name} onSelect={() => onSelect(project.id)}>
      <MarkIcon project={project} />
    </ProjectMark>
  )
}

export const SidebarProjectSwitcher = memo(function SidebarProjectSwitcher({
  projects,
  activeProjectId,
  onSelectProject,
  onAddProject,
  onOpenHostSettings = openHostSettings,
  onRenameProject = performRenameProject,
}: SidebarProjectSwitcherProps) {
  const scale = useHeaderScale()
  if (projects.length === 0 && !onAddProject) return null

  const active = projects.find((p) => p.id === activeProjectId)
  const others = projects.filter((p) => p.id !== activeProjectId)

  return (
    <div
      data-testid="sidebar-project-switcher"
      style={scale?.bar}
      className={cn(
        'group/switcher flex shrink-0 items-center gap-2 overflow-hidden px-3',
        !scale && 'h-11',
      )}
    >
      <div className="flex min-w-0 flex-1 items-center gap-1">
        {active && (
          <ActiveProject
            project={active}
            onOpenHostSettings={onOpenHostSettings}
            onRenameProject={onRenameProject}
          />
        )}
      </div>
      {onAddProject && (
        <AddProjectButton onAdd={onAddProject} revealOnHover={projects.length > 1} />
      )}
      {others.map((project) => (
        <OtherProjectMark key={project.id} project={project} onSelect={onSelectProject} />
      ))}
    </div>
  )
})
