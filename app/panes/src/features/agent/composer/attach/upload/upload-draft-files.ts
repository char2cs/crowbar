import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/upload/attachment-upload'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'

export function uploadDraftFiles(
  wsId: string,
  chatId: string,
  files: DraftFile[],
): Promise<string[]> {
  return Promise.all(
    files.map((file) =>
      uploadAttachmentMarkdown(wsId, chatId, file instanceof File ? { file } : { path: file.path }),
    ),
  )
}
