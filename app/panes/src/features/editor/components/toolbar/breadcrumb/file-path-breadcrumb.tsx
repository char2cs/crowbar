import type { Dispatch, MouseEvent, SetStateAction } from 'react'
import { ArrowLeft } from '@phosphor-icons/react'
import { useRef, useState } from 'react'
import { EDITOR_CONSTANTS } from '@/features/editor/config/constants'
import { logger } from '@/features/editor/lib/logger'
import { openPreview } from '@/features/editor/documents/open/open-preview'
import { workspaceRef } from '@/lib/api/document/documents'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import { Button } from '@/components/ui/button/button'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { dropdownItemClassName } from '@/components/ui/dropdown/dropdown-styles'
import { normalizePath } from '@/lib/file/file-paths'
import { breadcrumbSegmentPath, loadDirectoryEntries } from './breadcrumb-directory'
import { PathBreadcrumb } from './path-breadcrumb'

const EDITOR_LOG_SCOPE = 'Editor'
const GO_BACK_FAILURE = 'Failed to go back:'
const LOAD_DIRECTORY_FAILURE = 'Failed to load directory contents:'
const LOAD_FOLDER_FAILURE = 'Failed to load folder contents:'
const DROPDOWN_OFFSET_PX = 2
const GHOST = 'ghost'
const GO_BACK_CLASS = dropdownItemClassName(
  'justify-start border-border/70 border-b text-muted-foreground hover:text-foreground',
)
const DROPDOWN_STYLE = {
  zIndex: EDITOR_CONSTANTS.Z_INDEX.DROPDOWN,
  maxHeight: `${EDITOR_CONSTANTS.BREADCRUMB_DROPDOWN_MAX_HEIGHT}px`,
  minWidth: `${EDITOR_CONSTANTS.DROPDOWN_MIN_WIDTH}px`,
}

interface FilePathBreadcrumbProps {
  filePath: string
  workspaceId: string | null
  interactive?: boolean
  className?: string
}

interface DropdownState {
  segmentIndex: number
  x: number
  y: number
  items: FileEntry[]
  currentPath: string
  navigationStack: string[]
}

type SetDropdown = Dispatch<SetStateAction<DropdownState | null>>

interface DropdownContext {
  workspaceId: string
  segments: string[]
  dropdown: DropdownState | null
  setDropdown: SetDropdown
  buttons: (HTMLButtonElement | null)[]
}

async function navigateTo(workspaceId: string, path: string) {
  try {
    await openPreview(workspaceRef(workspaceId, path))
  } catch (error) {
    logger.error(EDITOR_LOG_SCOPE, 'Failed to navigate to path:', path, error)
  }
}

async function loadEntries(
  workspaceId: string,
  path: string,
  onLoaded: (items: FileEntry[]) => void,
  failure: string,
): Promise<void> {
  try {
    onLoaded(await loadDirectoryEntries(workspaceId, path))
  } catch (error) {
    logger.error(EDITOR_LOG_SCOPE, failure, error)
  }
}

function pathSegments(filePath: string): string[] {
  if (!filePath) return []
  if (filePath.includes('://')) return [filePath.split('://')[1] || filePath]
  return normalizePath(filePath).split('/').filter(Boolean)
}

function descend(prev: DropdownState | null, items: FileEntry[], path: string) {
  if (!prev) return null
  return {
    ...prev,
    items,
    currentPath: path,
    navigationStack: [...prev.navigationStack, prev.currentPath],
  }
}

function ascend(prev: DropdownState | null, items: FileEntry[], path: string) {
  if (!prev) return null
  return {
    ...prev,
    items,
    currentPath: path,
    navigationStack: prev.navigationStack.slice(0, -1),
  }
}

function showDropdown(
  ctx: DropdownContext,
  segmentIndex: number,
  dirPath: string,
  items: FileEntry[],
): void {
  const button = ctx.buttons[segmentIndex]
  if (!button) return
  const rect = button.getBoundingClientRect()
  ctx.setDropdown({
    segmentIndex,
    x: rect.left,
    y: rect.bottom + DROPDOWN_OFFSET_PX,
    items,
    currentPath: dirPath,
    navigationStack: [],
  })
}

async function clickSegment(ctx: DropdownContext, segmentIndex: number): Promise<void> {
  const { workspaceId, segments, dropdown, setDropdown } = ctx
  const dirPath = breadcrumbSegmentPath(segments, segmentIndex)
  if (segmentIndex === segments.length - 1) return navigateTo(workspaceId, dirPath)
  if (dropdown?.segmentIndex === segmentIndex) return setDropdown(null)
  const show = (items: FileEntry[]) => showDropdown(ctx, segmentIndex, dirPath, items)
  return loadEntries(workspaceId, dirPath, show, LOAD_DIRECTORY_FAILURE)
}

async function goBack(ctx: DropdownContext): Promise<void> {
  const previousPath = ctx.dropdown?.navigationStack.at(-1)
  if (previousPath === undefined) return
  const apply = (items: FileEntry[]) => ctx.setDropdown((prev) => ascend(prev, items, previousPath))
  return loadEntries(ctx.workspaceId, previousPath, apply, GO_BACK_FAILURE)
}

async function selectItem(ctx: DropdownContext, item: FileEntry): Promise<void> {
  const { workspaceId, setDropdown } = ctx
  if (item.isDir) {
    const enter = (items: FileEntry[]) => setDropdown((prev) => descend(prev, items, item.path))
    return loadEntries(workspaceId, item.path, enter, LOAD_FOLDER_FAILURE)
  }
  await navigateTo(workspaceId, item.path)
  setDropdown(null)
}

function GoBackButton({ onClick }: { onClick: () => void }) {
  return (
    <Button onClick={onClick} variant={GHOST} className={GO_BACK_CLASS} compact>
      <ArrowLeft className="shrink-0" />
      <span>Go back</span>
    </Button>
  )
}

function BreadcrumbDropdown({ dropdown, ctx }: { dropdown: DropdownState; ctx: DropdownContext }) {
  return (
    <Dropdown
      isOpen
      point={{ x: dropdown.x, y: dropdown.y }}
      onClose={() => ctx.setDropdown(null)}
      className="breadcrumb-dropdown min-w-0"
      style={DROPDOWN_STYLE}
    >
      {dropdown.navigationStack.length > 0 && <GoBackButton onClick={() => goBack(ctx)} />}

      {dropdown.items.map((item) => (
        <Button
          key={item.path}
          onClick={() => selectItem(ctx, item)}
          variant={GHOST}
          compact
          className={dropdownItemClassName('justify-start')}
        >
          <PathBreadcrumb segments={[item.name]} fullPath={item.path} className="overflow-hidden" />
        </Button>
      ))}
    </Dropdown>
  )
}

export function FilePathBreadcrumb({
  filePath,
  workspaceId,
  interactive: interactiveProp = true,
  className,
}: FilePathBreadcrumbProps) {
  const interactive = interactiveProp && workspaceId !== null
  const [dropdown, setDropdown] = useState<DropdownState | null>(null)
  const buttonRefs = useRef<(HTMLButtonElement | null)[]>([])
  const segments = pathSegments(filePath)

  if (segments.length === 0) return null

  const ctx: DropdownContext | null =
    workspaceId === null
      ? null
      : { workspaceId, segments, dropdown, setDropdown, buttons: buttonRefs.current }
  const handleSegmentClick = (segmentIndex: number, event: MouseEvent<HTMLButtonElement>) => {
    event.preventDefault()
    event.stopPropagation()
    if (ctx) void clickSegment(ctx, segmentIndex)
  }
  const setSegmentRef = (index: number, element: HTMLButtonElement | null) => {
    buttonRefs.current[index] = element
  }

  return (
    <>
      <PathBreadcrumb
        segments={segments}
        fullPath={filePath}
        interactive={interactive}
        onSegmentClick={interactive ? handleSegmentClick : undefined}
        setSegmentRef={interactive ? setSegmentRef : undefined}
        className={className}
      />
      {interactive && dropdown && ctx && <BreadcrumbDropdown dropdown={dropdown} ctx={ctx} />}
    </>
  )
}
