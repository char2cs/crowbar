import { useEffect, useRef, type ComponentProps } from 'react'
import type React from 'react'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import { Input } from '@/components/ui/input/input'
import {
  SIDEBAR_FILE_ROW_ICON_SIZE,
  SidebarFileRow,
} from '@/components/sidebar/row/sidebar-file-row'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { DirectoryChevron } from '../directory-chevron'

interface FileNameInputProps {
  file: FileEntry
  editingValue: string
  onEditingValueChange: (value: string) => void
  onKeyDown: (e: React.KeyboardEvent, file: FileEntry) => void
  onBlur: (file: FileEntry) => void
}

interface FileExplorerEditRowProps extends FileNameInputProps {
  geometry: Required<
    Pick<ComponentProps<typeof SidebarFileRow>, 'depth' | 'indentSize' | 'height' | 'guides'>
  >
}

function FileNameInput({
  file,
  editingValue,
  onEditingValueChange,
  onKeyDown,
  onBlur,
}: FileNameInputProps) {
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    const el = inputRef.current
    el?.focus()
    el?.scrollIntoView({ behavior: 'smooth', block: 'center', inline: 'nearest' })
  }, [])

  const seedRenameValue = () => {
    if (file.isRenaming) onEditingValueChange(file.name)
  }

  return (
    <Input
      ref={inputRef}
      type="text"
      autoCapitalize="none"
      autoComplete="off"
      autoCorrect="off"
      spellCheck="false"
      value={editingValue}
      onFocus={seedRenameValue}
      onChange={(e) => onEditingValueChange(e.target.value)}
      onKeyDown={(e) => onKeyDown(e, file)}
      onBlur={() => onBlur(file)}
      className="ui-font flex-1 border-foreground border-b px-0 focus:border-muted-foreground"
      placeholder={file.isDir ? 'folder name' : 'file name'}
    />
  )
}

export function FileExplorerEditRow({ geometry, ...input }: FileExplorerEditRowProps) {
  const isDir = input.file.isDir ?? false

  return (
    <SidebarFileRow
      {...geometry}
      leading={<DirectoryChevron isDir={isDir} isExpanded={false} />}
      icon={
        <FileExplorerIcon
          fileName={isDir ? 'folder' : 'file'}
          isDir={isDir}
          isExpanded={false}
          className="shrink-0 text-muted-foreground"
          size={SIDEBAR_FILE_ROW_ICON_SIZE}
        />
      }
      editor={<FileNameInput {...input} />}
    />
  )
}
