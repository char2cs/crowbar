import { uploadAttachmentMarkdown } from '@/features/agent/composer/lib/attachment-upload'
import type { DraftFile } from '@/features/agent/composer/lib/draft-files'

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
