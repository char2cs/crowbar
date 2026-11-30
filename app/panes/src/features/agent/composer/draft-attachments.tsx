import { Button } from '@/components/ui/button'
import { CloseIcon } from '@/features/agent/shared/agent-icons'

const keys = new WeakMap<File, string>()

function keyOf(file: File): string {
  const key = keys.get(file) ?? crypto.randomUUID()
  keys.set(file, key)
  return key
}

export function DraftAttachments(props: { files: File[]; onRemove: (index: number) => void }) {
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
            title={`Remove ${file.name}`}
            onClick={() => props.onRemove(index)}
          >
            <CloseIcon />
          </Button>
        </li>
      ))}
    </ul>
  )
}
