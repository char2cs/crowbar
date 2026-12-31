interface UploadPath {
  path: string
  name?: string
  size?: number
}

export type UploadChatAttachmentInput = { file: File } | UploadPath
