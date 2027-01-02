import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/attachment-upload'
import { changeDraftFiles, draftFileOf } from '@/features/agent/composer/draft/persist/draft-file'
import { isOffline, reportBackground } from '@/lib/errors/report'

export async function uploadOrWait(
  ...upload: Parameters<typeof uploadAttachmentMarkdown>
): Promise<string | null> {
  const [, chatId, input, options] = upload
  try {
    return await uploadAttachmentMarkdown(...upload)
  } catch (err) {
    const staysFailed = options?.signal?.aborted || !isOffline(err)
    if (staysFailed) throw err
    reportBackground(err, { action: 'Could not attach that file' })
    await changeDraftFiles(chatId, (held) => [...held, draftFileOf(input)])
    return null
  }
}
