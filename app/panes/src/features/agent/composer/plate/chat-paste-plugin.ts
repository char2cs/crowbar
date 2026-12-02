import { createPlatePlugin, type PlateEditor } from 'platejs/react'
import { CodeBlockPlugin } from '@platejs/code-block/react'
import { nanoid } from 'nanoid'
import { shouldWrapAsTextAttachment } from '@/features/agent/composer/lib/paste-threshold'
import { exceedsInlineSizeCap } from '@/features/agent/composer/lib/inline-attachment-cap'
import {
  imageMarkdown,
  textAttachmentMarkdown,
} from '@/features/agent/composer/lib/attachment-markdown'
import { uploadAttachmentMarkdown } from '@/features/agent/composer/lib/attachment-upload'
import { uploadChatAttachment } from '@/features/agent/api/upload-chat-attachment'
import {
  insertAttachmentMarkdownInto,
  insertPendingImageInto,
  settlePendingImageInto,
} from '@/features/agent/composer/plate/chat-attachment-insert'
import { report, UNREACHED } from '@/lib/errors/report'

type PastedKind = 'image' | 'file' | 'text'

type PasteFileSink = (editor: PlateEditor, files: File[], kind: PastedKind) => void

const ATTACHMENT_FENCE_LANG_PREFIXES = ['text-attachment:', 'excalidraw:']

function isRealCodeBlock(node: { type?: string; lang?: unknown }): boolean {
  if (node.type !== CodeBlockPlugin.key) return false
  const lang = typeof node.lang === 'string' ? node.lang : ''
  return !ATTACHMENT_FENCE_LANG_PREFIXES.some((prefix) => lang.startsWith(prefix))
}

export function chatUploadSink(wsId: string, chatId: string): PasteFileSink {
  return (editor, files, kind) => {
    const failed = (err: unknown) =>
      report(err, { action: `Could not attach that ${kind}`, fallback: UNREACHED })
    for (const file of files) {
      if (kind === 'image') {
        // react-doctor-disable-next-line no-create-object-url-without-revoke -- revoked in chat-attachment-insert.ts's settlePendingImageInto, called on both the .then and .catch below with this same objectUrl; the rule can't trace it across that async boundary.
        const objectUrl = URL.createObjectURL(file)
        insertPendingImageInto(editor, objectUrl, file.name)
        void uploadChatAttachment(wsId, chatId, { file })
          .then((result) => {
            settlePendingImageInto(editor, objectUrl, imageMarkdown(result.filename, result.ref))
          })
          .catch((err) => {
            settlePendingImageInto(editor, objectUrl, null)
            failed(err)
          })
        continue
      }
      void uploadAttachmentMarkdown(wsId, chatId, { file })
        .then((markdown) => {
          insertAttachmentMarkdownInto(editor, markdown)
        })
        .catch(failed)
    }
  }
}

export function createChatPastePlugin(sink: PasteFileSink) {
  let shiftHeld = false

  return createPlatePlugin({
    key: 'agent-chat-paste',
    handlers: {
      onKeyDown: ({ event }) => {
        if (event.key === 'Shift') shiftHeld = true
      },
      onKeyUp: ({ event }) => {
        if (event.key === 'Shift') shiftHeld = false
      },
      onPaste: ({ editor, event }) => {
        if (shiftHeld) return

        const inCodeBlock = editor.api.above({ match: isRealCodeBlock })
        if (inCodeBlock) return

        const clipboard = event.clipboardData
        const imageItem = Array.from(clipboard?.items ?? []).find((item) =>
          item.type.startsWith('image/'),
        )
        if (imageItem) {
          event.preventDefault()
          const file = imageItem.getAsFile()
          if (file) sink(editor, [file], 'image')
          return true
        }

        const otherFiles = Array.from(clipboard?.files ?? [])
        if (otherFiles.length > 0) {
          event.preventDefault()
          sink(editor, otherFiles, 'file')
          return true
        }

        const text = clipboard?.getData('text/plain') ?? ''
        if (!shouldWrapAsTextAttachment(text)) return

        event.preventDefault()

        if (exceedsInlineSizeCap(text)) {
          sink(editor, [new File([text], 'pasted.txt', { type: 'text/plain' })], 'text')
          return true
        }

        insertAttachmentMarkdownInto(editor, textAttachmentMarkdown(nanoid(), text))
        return true
      },
    },
  })
}
