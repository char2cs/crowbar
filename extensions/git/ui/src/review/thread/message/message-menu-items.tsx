import { Copy, PencilSimple, Trash } from '@phosphor-icons/react'

interface MessageMenuHandlers {
  canEdit: boolean
  canDelete: boolean
  onEdit(): void
  onCopy(): void
  onDelete(): void
}

export function messageMenuItems({
  canEdit,
  canDelete,
  onEdit,
  onCopy,
  onDelete,
}: MessageMenuHandlers) {
  const edit = { label: 'Edit', icon: <PencilSimple />, onSelect: onEdit }
  const copy = { label: 'Copy as Markdown', icon: <Copy />, onSelect: onCopy }
  const remove = {
    label: 'Delete',
    icon: <Trash />,
    onSelect: onDelete,
    destructive: true,
    separated: true,
  }
  return [...(canEdit ? [edit] : []), copy, ...(canDelete ? [remove] : [])]
}
