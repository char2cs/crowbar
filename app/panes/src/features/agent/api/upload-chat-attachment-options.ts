import type { UploadChatAttachmentInput } from '@/features/agent/api/upload-chat-attachment-input'
import type { UploadOptions } from '@/features/agent/api/upload-options'

export interface UploadChatAttachmentOptions extends UploadOptions {
  wsId: string
  chatId: string
  input: UploadChatAttachmentInput
  id?: string
}
