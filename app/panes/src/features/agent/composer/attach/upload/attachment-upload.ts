import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import type { UploadChatAttachmentInput } from '@/features/agent/api/upload/upload-chat-attachment-input'
import type { UploadOptions } from '@/features/agent/api/upload/upload-options'
import { markdownForUpload } from '@/features/agent/composer/attach/upload/attachment-markdown'
import {
  isCsvFile,
  resolveCsv,
  rowsToMarkdownTable,
} from '@/features/agent/composer/plate/attachments/csv-resolution'

export async function uploadAttachmentMarkdown(
  wsId: string,
  chatId: string,
  input: UploadChatAttachmentInput,
  options?: UploadOptions & { id?: string },
): Promise<string> {
  if ('file' in input && isCsvFile(input.file)) {
    const bytes = new Uint8Array(await input.file.arrayBuffer())
    const resolution = resolveCsv(bytes)
    if (resolution.kind === 'table') return rowsToMarkdownTable(resolution.rows)
  }
  const result = await uploadChatAttachment({ wsId, chatId, input, ...options })
  return markdownForUpload(result)
}
