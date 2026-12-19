import { useEffect } from 'react'
import { extensionAttachmentMarkdown } from '@/features/agent/composer/attach/upload/attachment-markdown'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'

export function useAttachFollow(insert: (markdown: string) => void): void {
  const onAttach = useSlotFeed((state) => state.onAttach)
  useEffect(
    () => onAttach(({ typeId, blobKey }) => insert(extensionAttachmentMarkdown(typeId, blobKey))),
    [onAttach, insert],
  )
}
