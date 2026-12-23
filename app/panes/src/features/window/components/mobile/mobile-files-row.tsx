import { GitStatusLetter, gitColourOf } from './git-status-letter'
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
      labelClassName={file.git && gitColourOf(file.git)}
      badge={file.git && <GitStatusLetter {...file.git} />}
      onClick={open}
    />
  )
}
