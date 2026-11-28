import { uploadAttachmentMarkdown } from '@/features/agent/composer/lib/attachment-upload'

export function uploadDraftFiles(wsId: string, chatId: string, files: File[]): Promise<string[]> {
  return Promise.all(files.map((file) => uploadAttachmentMarkdown(wsId, chatId, { file })))
}
