import { useState } from 'react'
import { Button } from '@/components/ui/button/button'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import { CloseIcon } from '@/features/agent/agent-icons'

function keyOf(keys: WeakMap<DraftFile, string>, file: DraftFile): string {
  const key = keys.get(file) ?? crypto.randomUUID()
  keys.set(file, key)
  return key
}

export function DraftAttachments(props: { files: DraftFile[]; onRemove: (index: number) => void }) {
  const [keys] = useState(() => new WeakMap<DraftFile, string>())
  if (props.files.length === 0) return null
  return (
    <ul className="thread-files">
      {props.files.map((file, index) => (
        <li key={keyOf(keys, file)}>
          <span>{file.name}</span>
          <Button
            variant="ghost"
            size="icon-xs"
            className="rounded-full"
            aria-label={`Remove ${file.name}`}
            tooltip={`Remove ${file.name}`}
            onClick={() => props.onRemove(index)}
          >
            <CloseIcon />
          </Button>
        </li>
      ))}
    </ul>
  )
}
