import { cn } from '@/lib/styling/class-names'
import { SidebarFileRow } from '@/components/sidebar/row/sidebar-file-row'
import { TreeGuides } from '@/components/sidebar/tree-guides'
import { TOUCH_ROW_METRICS } from '@/components/sidebar/row/row-metrics'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { DirectoryChevron } from '@/features/file-explorer/components/directory-chevron'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'
import type { NativeFilesEntry } from '@/features/window/native-chrome/screen/native-files-entry'
import type { PageIntent } from '@/features/window/native-chrome/chrome/page-intent'
import { postToShell } from '@/lib/shell/shell-page-bridge'

const M = TOUCH_ROW_METRICS

interface MobileFilesRowProps {
  row: VisibleFileTreeRow & { file: NativeFilesEntry }
  previousDepth: number
  nextDepth: number
  activePath: string | null
}

interface GitLook {
  label: string
  colour: string
}

const GIT_LOOKS: Readonly<Record<string, GitLook>> = Object.freeze({
  M: { label: 'Modified', colour: 'text-git-modified' },
  A: { label: 'Added', colour: 'text-git-added' },
  D: { label: 'Deleted', colour: 'text-git-deleted' },
  U: { label: 'Untracked', colour: 'text-git-untracked' },
  R: { label: 'Renamed', colour: 'text-git-renamed' },
})

const TONE_COLOURS: Readonly<Record<string, string>> = Object.freeze({
  positive: 'text-git-added',
  negative: 'text-git-deleted',
  warning: 'text-git-modified',
  accent: 'text-git-renamed',
})

function gitLookOf({ letter, tone }: { letter: string; tone: string }): GitLook {
  const known = Object.hasOwn(GIT_LOOKS, letter) ? GIT_LOOKS[letter] : undefined
  const colour = letter === 'U' ? known?.colour : TONE_COLOURS[tone]
  return { label: known?.label ?? letter, colour: colour ?? '' }
}

function GitStatusLetter({ letter, look }: { letter: string; look: GitLook }) {
  return (
    <span
      className={cn(
        'file-tree-git-letter shrink-0 select-none font-mono text-[10px] leading-none opacity-80',
        look.colour,
      )}
      aria-label={look.label}
    >
      {letter}
    </span>
  )
}

function RowIcon({ file, isExpanded }: { file: NativeFilesEntry; isExpanded: boolean }) {
  return (
    <FileExplorerIcon
      fileName={file.name}
      isDir={file.isDir}
      isExpanded={isExpanded}
      isSymlink={file.isSymlink}
      className="shrink-0 text-muted-foreground"
      size={M.glyph}
    />
  )
}

export function MobileFilesRow({ row, previousDepth, nextDepth, activePath }: MobileFilesRowProps) {
  const { file, depth, isExpanded } = row
  const isActive = file.path === activePath
  const look = file.git && gitLookOf(file.git)
  const open = () =>
    postToShell<PageIntent>('files', {
      type: file.isDir ? 'toggleDir' : 'openFile',
      path: file.path,
    })

  return (
    <SidebarFileRow
      role="treeitem"
      aria-level={depth + 1}
      aria-expanded={file.isDir ? isExpanded : undefined}
      aria-selected={isActive}
      data-path={file.path}
      depth={depth}
      indentSize={M.indent}
      baseIndent={M.padX}
      height={M.height}
      selected={isActive}
      className={file.ignored ? 'opacity-50' : undefined}
      guides={
        <TreeGuides
          depth={depth}
          baseIndent={M.padX}
          indentSize={M.indent}
          previousDepth={previousDepth}
          nextDepth={nextDepth}
        />
      }
      leading={<DirectoryChevron isDir={file.isDir} isExpanded={isExpanded} />}
      icon={<RowIcon file={file} isExpanded={isExpanded} />}
      label={row.displayName ?? file.name}
      labelClassName={look?.colour}
      badge={file.git && look && <GitStatusLetter letter={file.git.letter} look={look} />}
      onClick={open}
    />
  )
}
