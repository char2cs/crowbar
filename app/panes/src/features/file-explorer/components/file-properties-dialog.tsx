import { Info } from '@phosphor-icons/react'
import { AppDialog as Dialog } from '@/components/ui/dialog-host/app-dialog'
import type { FileProperties } from '@/features/file-explorer/lib/file-properties'

const LABEL_CLASS = 'text-muted-foreground'

export function FilePropertiesDialog({
  properties,
  onClose,
}: {
  properties: FileProperties
  onClose: () => void
}) {
  return (
    <Dialog title="Properties" icon={Info} onClose={onClose} size="md">
      <dl className="grid grid-cols-[72px_1fr] gap-x-3 gap-y-2 ui-font ui-text-sm">
        <dt className={LABEL_CLASS}>File</dt>
        <dd className="min-w-0 break-words text-foreground">{properties.fileName}</dd>
        <dt className={LABEL_CLASS}>Path</dt>
        <dd className="min-w-0 break-words text-foreground">{properties.path}</dd>
        <dt className={LABEL_CLASS}>Type</dt>
        <dd className="text-foreground">{properties.type}</dd>
      </dl>
    </Dialog>
  )
}
