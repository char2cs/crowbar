<<<<<<< HEAD:app/panes/src/features/agent/composer/draft-attachments.tsx
import { Button } from '@/components/ui/button/button'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
=======
import { Button } from '@/components/ui/button/button'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/attach/staged/draft-attachments.tsx
import { CloseIcon } from '@/features/agent/shared/agent-icons'

const keys = new WeakMap<DraftFile, string>()

function keyOf(file: DraftFile): string {
  const key = keys.get(file) ?? crypto.randomUUID()
  keys.set(file, key)
  return key
}

export function DraftAttachments(props: { files: DraftFile[]; onRemove: (index: number) => void }) {
  if (props.files.length === 0) return null
  return (
    <ul className="thread-files">
      {props.files.map((file, index) => (
        <li key={keyOf(file)}>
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
