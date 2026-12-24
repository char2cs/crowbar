import type { ReactNode } from 'react'
import { useStore } from 'zustand'
import { Eye, MagnifyingGlass as Search } from '@phosphor-icons/react'
import { useShallow } from 'zustand/react/shallow'
import { EditorStatusActions } from '@/features/editor/components/toolbar/editor-status-actions'
import type { BreadcrumbProps } from '@/features/editor/components/toolbar/breadcrumb/breadcrumb-props'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import { documentRefOf, HOST_AUTHORITY } from '@/features/editor/documents/document-ref'
import { documentText } from '@/features/editor/documents/model/document-text'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { Button } from '@/components/ui/button/button'
import { FilePathBreadcrumb } from './file-path-breadcrumb'

const MARKDOWN_EXTENSIONS = ['md', 'markdown']
const HTML_EXTENSIONS = ['html', 'htm']
const BUTTON_CLASS = 'rounded text-muted-foreground'
const SEPARATOR_CLASS = 'mx-1 h-3.5 w-px bg-border/70'
const TOOLTIP_BELOW = 'bottom'
const GHOST = 'ghost'

const PREVIEW_TYPES = { markdown: 'markdownPreview', html: 'htmlPreview' } as const

type PreviewKind = keyof typeof PREVIEW_TYPES
type BufferSnapshot = WindowPaneState['buffers'][number]

function previewKindOf(path: string | undefined): PreviewKind | null {
  const extension = path?.split('.').pop()?.toLowerCase() ?? ''
  if (MARKDOWN_EXTENSIONS.includes(extension)) return 'markdown'
  if (HTML_EXTENSIONS.includes(extension)) return 'html'
  return null
}

function summarizeBuffer(buffer: BufferSnapshot) {
  const hostOwned = isEditorContent(buffer) && buffer.authority === HOST_AUTHORITY
  return {
    id: buffer.id,
    path: buffer.path,
    name: buffer.name,
    type: buffer.type,
    workspaceId: hostOwned ? null : buffer.workspaceId,
  }
}

function useActiveBuffer(bufferId: string | null) {
  return useStore(
    windowPaneStore,
    useShallow((state) => {
      const buffer = bufferId ? state.buffers.find((candidate) => candidate.id === bufferId) : null
      return buffer ? summarizeBuffer(buffer) : null
    }),
  )
}

function useResolvedBuffer({
  paneId,
  bufferId,
  editorViewKey,
}: Pick<BreadcrumbProps, 'paneId' | 'bufferId' | 'editorViewKey'>) {
  const resolvedBufferId = useStore(
    windowPaneStore,
    (state) => bufferId ?? state.panes[paneId ?? state.activePaneId]?.activeEditorTabId ?? null,
  )
  const resolvedEditorViewKey =
    editorViewKey ?? (paneId && resolvedBufferId ? `${paneId}:${resolvedBufferId}` : editorViewKey)
  const activeBuffer = useActiveBuffer(resolvedBufferId)
  return { resolvedBufferId, resolvedEditorViewKey, activeBuffer }
}

function openPreview(bufferId: string | null, paneId: string | undefined): void {
  const state = windowPaneStore.getState()
  const buffer = bufferId ? state.buffers.find((candidate) => candidate.id === bufferId) : null
  if (!buffer || !isEditorContent(buffer)) return
  if (!buffer.path) return
  const kind = previewKindOf(buffer.path)
  if (!kind) return
  const source = documentRefOf(buffer)
  const preview = {
    name: `${buffer.name} (Preview)`,
    content: documentText(source) ?? '',
    source,
  }
  state.bufferActions.openContent({ type: PREVIEW_TYPES[kind], ...preview }, { paneId })
}

function PreviewButton({ onClick }: { onClick: () => void }) {
  return (
    <Button
      onClick={onClick}
      variant={GHOST}
      className={BUTTON_CLASS}
      aria-label="Preview"
      tooltip="Preview"
      tooltipSide={TOOLTIP_BELOW}
      compact
    >
      <Eye />
    </Button>
  )
}

function FindButton({ onClick }: { onClick: () => void }) {
  return (
    <Button
      onClick={onClick}
      variant={GHOST}
      className={BUTTON_CLASS}
      aria-label="Find in file"
      tooltip="Find in file"
      tooltipSide={TOOLTIP_BELOW}
      compact
    >
      <Search />
    </Button>
  )
}

interface DefaultActionsProps {
  canPreview: boolean
  bufferId: string | undefined
  editorViewKey: string | null | undefined
  onPreview: () => void
  onFind: (() => void) | undefined
}

function DefaultActions({
  canPreview,
  bufferId,
  editorViewKey,
  onPreview,
  onFind,
}: DefaultActionsProps) {
  return (
    <>
      {canPreview && <PreviewButton onClick={onPreview} />}
      {onFind && <FindButton onClick={onFind} />}
      <div className={SEPARATOR_CLASS} />
      <EditorStatusActions bufferId={bufferId} editorViewKey={editorViewKey} />
    </>
  )
}

function BreadcrumbBar({
  pathCrumb,
  extraLeft,
  actions,
  children,
}: {
  pathCrumb: ReactNode
  extraLeft: ReactNode
  actions: ReactNode
  children: ReactNode
}) {
  return (
    <div className="flex min-h-7 select-none items-center justify-between px-3 py-1">
      <div className="ui-font flex min-w-0 items-center gap-2 text-muted-foreground ui-text-xs">
        {pathCrumb}
        {extraLeft}
      </div>
      <div className="flex items-center gap-1">
        {actions}
        {actions && children ? <div className={SEPARATOR_CLASS} /> : null}
        {children}
      </div>
    </div>
  )
}

export default function Breadcrumb({
  paneId,
  bufferId,
  editorViewKey,
  filePathOverride,
  rightContent,
  extraLeftContent,
  showDefaultActions = true,
  interactive = true,
  showPath = true,
  onFind,
}: BreadcrumbProps = {}) {
  const { resolvedBufferId, resolvedEditorViewKey, activeBuffer } = useResolvedBuffer({
    paneId,
    bufferId,
    editorViewKey,
  })
  const showBreadcrumbPath = useSettingsStore((state) => state.settings.coreFeatures.breadcrumbs)

  const filePath = filePathOverride ?? activeBuffer?.path ?? ''
  if (!filePath) return null

  const canPreview = activeBuffer?.type === 'editor' && previewKindOf(activeBuffer.path) !== null
  const defaultActions =
    showDefaultActions && activeBuffer ? (
      <DefaultActions
        canPreview={canPreview}
        bufferId={resolvedBufferId ?? undefined}
        editorViewKey={resolvedEditorViewKey}
        onPreview={() => openPreview(resolvedBufferId, paneId)}
        onFind={onFind}
      />
    ) : null
  const pathVisible = showPath && showBreadcrumbPath && activeBuffer
  const pathCrumb = pathVisible ? (
    <FilePathBreadcrumb
      filePath={filePath}
      workspaceId={activeBuffer.workspaceId}
      interactive={interactive}
    />
  ) : null

  return (
    <BreadcrumbBar pathCrumb={pathCrumb} extraLeft={extraLeftContent} actions={defaultActions}>
      {rightContent}
    </BreadcrumbBar>
  )
}
