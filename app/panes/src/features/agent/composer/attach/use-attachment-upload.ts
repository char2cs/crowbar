import { useCallback } from 'react'
import type { UploadChatAttachmentInput } from '@/features/agent/api/upload/upload-chat-attachment-input'
import { uploadOrWait } from '@/features/agent/composer/attach/upload-or-wait'
import {
  holdDraftPicture,
  settleDraftPicture,
} from '@/features/agent/composer/draft/persist/draft-persistence'
import { report, UNREACHED } from '@/lib/errors/report'

const IMAGE_PREFIX = 'image/'

interface PreviewCallbacks {
  onInsertPendingImage?: (objectUrl: string, alt: string) => void
  onSettlePendingImage?: (objectUrl: string, finalMarkdown: string | null) => void
}

interface AttachmentUploadScope extends PreviewCallbacks {
  wsId: string
  chatId: string
  onInsert: (markdown: string) => void
}

interface PreviewTarget {
  file: File
  insert: (objectUrl: string, alt: string) => void
  settle: (objectUrl: string, finalMarkdown: string | null) => void
}

const reportFailure = (err: unknown) =>
  report(err, { action: 'Could not attach that file', fallback: UNREACHED })

function previewTarget(
  callbacks: PreviewCallbacks,
  input: UploadChatAttachmentInput,
): PreviewTarget | null {
  const { onInsertPendingImage: insert, onSettlePendingImage: settle } = callbacks
  const unwired = !insert || !settle
  if (unwired || !('file' in input)) return null
  if (!input.file.type.startsWith(IMAGE_PREFIX)) return null
  return { file: input.file, insert, settle }
}

async function uploadPreviewed(
  scope: AttachmentUploadScope,
  input: UploadChatAttachmentInput,
  target: PreviewTarget,
) {
  const objectUrl = URL.createObjectURL(target.file)
  const settle = (markdown: string | null) => {
    target.settle(objectUrl, markdown)
    settleDraftPicture(scope.chatId, objectUrl, markdown)
  }
  holdDraftPicture(objectUrl)
  target.insert(objectUrl, target.file.name)
  try {
    settle(await uploadOrWait(scope.wsId, scope.chatId, input))
  } catch (err) {
    settle(null)
    reportFailure(err)
  }
}

async function uploadPlain(scope: AttachmentUploadScope, input: UploadChatAttachmentInput) {
  try {
    const markdown = await uploadOrWait(scope.wsId, scope.chatId, input)
    if (markdown !== null) scope.onInsert(markdown)
  } catch (err) {
    reportFailure(err)
  }
}

export function useAttachmentUpload(scope: AttachmentUploadScope) {
  const { wsId, chatId, onInsert, onInsertPendingImage, onSettlePendingImage } = scope
  const uploadAndInsert = useCallback(
    async (input: UploadChatAttachmentInput) => {
      const callbacks = { onInsertPendingImage, onSettlePendingImage }
      const target = previewTarget(callbacks, input)
      if (target) return uploadPreviewed({ wsId, chatId, onInsert, ...callbacks }, input, target)
      return uploadPlain({ wsId, chatId, onInsert }, input)
    },
    [wsId, chatId, onInsert, onInsertPendingImage, onSettlePendingImage],
  )

  return { uploadAndInsert }
}
