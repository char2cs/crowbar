import { useState } from 'react'
import { Button } from '@/components/ui/button/button'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import { CloseIcon } from '@/features/agent/agent-icons'

function keyOf(keys: WeakMap<DraftFile, string>, file: DraftFile): string {
  const key = keys.get(file) ?? crypto.randomUUID()
  keys.set(file, key)
  return key
}

interface DraftAttachmentsProps {
  files: DraftFile[]
  note?: string
  onRemove: (index: number, file: DraftFile) => void
}

export function DraftAttachments(props: DraftAttachmentsProps) {
  const [keys] = useState(() => new WeakMap<DraftFile, string>())
  if (props.files.length === 0) return null
  return (
    <ul className="thread-files">
      {props.files.map((file, index) => (
        <li key={keyOf(keys, file)}>
          <span>{file.name}</span>
          {props.note && <em>{props.note}</em>}
          <Button
            variant="ghost"
            size="icon-xs"
            className="rounded-full"
            aria-label={`Remove ${file.name}`}
            tooltip={`Remove ${file.name}`}
            onClick={() => props.onRemove(index, file)}
          >
            <CloseIcon />
          </Button>
        </li>
      ))}
    </ul>
  )
}
