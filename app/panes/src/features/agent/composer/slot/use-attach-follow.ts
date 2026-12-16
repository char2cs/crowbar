import { useEffect } from 'react'
import { extensionAttachmentMarkdown } from '@/features/agent/composer/lib/attachment-markdown'
import { useSlotFeed } from './slot-feed'

export function useAttachFollow(insert: (markdown: string) => void): void {
  const onAttach = useSlotFeed((state) => state.onAttach)
  useEffect(
    () => onAttach(({ typeId, blobKey }) => insert(extensionAttachmentMarkdown(typeId, blobKey))),
    [onAttach, insert],
  )
}
