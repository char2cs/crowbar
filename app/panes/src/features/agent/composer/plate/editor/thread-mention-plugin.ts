import type { TElement } from 'platejs'
import { createPlatePlugin } from 'platejs/react'
import { threadOfUrl } from '@/features/agent/composer/plate/attachments/link/thread-ref'

const mentionsThread = ({ url }: TElement) => typeof url === 'string' && threadOfUrl(url) !== null

export const ThreadMentionPlugin = createPlatePlugin({
  key: 'agent-chat-thread-mention',
}).overrideEditor(({ api: { isVoid } }) => ({
  api: { isVoid: (node) => mentionsThread(node as TElement) || isVoid(node) },
}))
