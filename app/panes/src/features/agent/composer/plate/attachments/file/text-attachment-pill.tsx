'use client'

import { useState } from 'react'
import { FileText } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/text-attachment-pill.tsx
import { AppDialog } from '@/components/ui/dialog-host/app-dialog'
import { ATTACHMENT_BOX_CLASS } from './attachment-box'
=======
import { AppDialog } from '@/components/ui/dialog-host/app-dialog'
import { ATTACHMENT_BOX_CLASS } from '@/features/agent/composer/plate/attachments/attachment-box'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/file/text-attachment-pill.tsx

const PILL_ICON_SIZE = 28

interface TextAttachmentPillProps {
  text: string
}

function countLines(text: string): number {
  return text.length === 0 ? 0 : text.split('\n').length
}

export function TextAttachmentPill({ text }: TextAttachmentPillProps) {
  const [open, setOpen] = useState(false)
  const lineCount = countLines(text)

  return (
    <>
      <button type="button" onClick={() => setOpen(true)} className={ATTACHMENT_BOX_CLASS}>
        <FileText size={PILL_ICON_SIZE} className="shrink-0 text-muted-foreground" />
        <span className="line-clamp-2 w-full break-words px-1 font-medium text-foreground text-xs">
          Pasted text
        </span>
        <span className="text-[11px] text-muted-foreground">
          {lineCount} {lineCount === 1 ? 'line' : 'lines'}
        </span>
      </button>
      {open && (
        <AppDialog
          title="Pasted text"
          icon={FileText}
          size="lg"
          onClose={() => setOpen(false)}
          classNames={{ content: 'overflow-auto p-4' }}
        >
          <pre
            data-testid="text-attachment-raw"
            className="whitespace-pre-wrap break-words font-mono text-xs"
          >
            {text}
          </pre>
        </AppDialog>
      )}
    </>
  )
}
