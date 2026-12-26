import type React from 'react'
import { CaretRight as ChevronRight } from '@phosphor-icons/react'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { Button } from '@/components/ui/button/button'
import Tooltip from '@/components/ui/tooltip/tooltip'
import { cn } from '@/lib/styling/class-names'
import { breadcrumbSegmentPath } from './breadcrumb-directory'

interface PathBreadcrumbProps {
  segments: string[]
  fullPath?: string
  interactive?: boolean
  onSegmentClick?: (index: number, event: React.MouseEvent<HTMLButtonElement>) => void
  setSegmentRef?: (index: number, element: HTMLButtonElement | null) => void
  className?: string
}

interface SegmentProps {
  segment: string
  path: string
  isLast: boolean
}

interface InteractiveSegmentProps extends SegmentProps {
  index: number
  onSegmentClick: PathBreadcrumbProps['onSegmentClick']
  setSegmentRef: PathBreadcrumbProps['setSegmentRef']
}

function InteractiveSegment({
  segment,
  path,
  isLast,
  index,
  onSegmentClick,
  setSegmentRef,
}: InteractiveSegmentProps) {
  return (
    <Button
      ref={(element) => setSegmentRef?.(index, element)}
      onClick={(event) => onSegmentClick?.(index, event)}
      variant="ghost"
      compact
      className={cn(
        'min-w-0 shrink gap-1 whitespace-nowrap rounded px-1 py-0.5 ui-text-xs',
        isLast
          ? 'font-medium text-foreground hover:text-foreground'
          : 'text-muted-foreground hover:text-foreground',
      )}
      tooltip={path}
      tooltipSide="bottom"
    >
      <span className="truncate">{segment}</span>
    </Button>
  )
}

function StaticSegment({ segment, path, isLast }: SegmentProps) {
  return (
    <Tooltip content={path} side="bottom" triggerClassName="min-w-0">
      <span
        className={cn(
          'truncate rounded px-1 py-0.5 ui-text-xs',
          isLast ? 'font-medium text-foreground' : 'text-muted-foreground',
        )}
      >
        {segment}
      </span>
    </Tooltip>
  )
}

interface PathSegmentProps {
  segments: string[]
  index: number
  interactive: boolean
  onSegmentClick: PathBreadcrumbProps['onSegmentClick']
  setSegmentRef: PathBreadcrumbProps['setSegmentRef']
}

function PathSegment({
  segments,
  index,
  interactive,
  onSegmentClick,
  setSegmentRef,
}: PathSegmentProps) {
  const segment = segments[index] ?? ''
  const path = breadcrumbSegmentPath(segments, index)
  const isLast = index === segments.length - 1
  return (
    <div className={cn('flex items-center gap-0.5', isLast ? 'min-w-0' : 'shrink-0')}>
      {index > 0 && <ChevronRight className="mx-0.5 shrink-0 text-muted-foreground" />}
      {interactive ? (
        <InteractiveSegment
          segment={segment}
          path={path}
          isLast={isLast}
          index={index}
          onSegmentClick={onSegmentClick}
          setSegmentRef={setSegmentRef}
        />
      ) : (
        <StaticSegment segment={segment} path={path} isLast={isLast} />
      )}
    </div>
  )
}

export function PathBreadcrumb({
  segments,
  fullPath,
  interactive = false,
  onSegmentClick,
  setSegmentRef,
  className,
}: PathBreadcrumbProps) {
  if (segments.length === 0) return null

  const fileName = segments[segments.length - 1] || fullPath || ''
  const segmentAt = (index: number) => (
    <PathSegment
      key={breadcrumbSegmentPath(segments, index)}
      segments={segments}
      index={index}
      interactive={interactive}
      onSegmentClick={onSegmentClick}
      setSegmentRef={setSegmentRef}
    />
  )

  return (
    <div className={cn('flex min-w-0 items-center gap-0.5 overflow-hidden', className)}>
      <span className="flex size-5 shrink-0 items-center justify-center rounded text-muted-foreground">
        <FileExplorerIcon
          fileName={fileName}
          isDir={false}
          isExpanded={false}
          className="text-muted-foreground"
        />
      </span>

      {segments.length > 1 && (
        <div
          role="group"
          aria-label="Folders"
          className="flex min-w-0 shrink-[9999] items-center gap-0.5 overflow-x-auto scrollbar-none"
        >
          {segments.slice(0, -1).map((_, index) => segmentAt(index))}
        </div>
      )}
      {segmentAt(segments.length - 1)}
    </div>
  )
}
