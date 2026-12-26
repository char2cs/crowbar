import type { UploadChatAttachmentInput } from '@/features/agent/api/upload/upload-chat-attachment-input'
import type { UploadOptions } from '@/features/agent/api/upload/upload-options'

export interface UploadChatAttachmentOptions extends UploadOptions {
  wsId: string
  chatId: string
  input: UploadChatAttachmentInput
  id?: string
}
