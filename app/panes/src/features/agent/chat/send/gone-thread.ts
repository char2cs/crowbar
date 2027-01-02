import { ElementApi, NodeApi, type Descendant } from 'platejs'
import {
  threadOfUrl,
  type ThreadRef,
} from '@/features/agent/composer/plate/attachments/link/thread-ref'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { isThreadGone } from '@/features/window/space-rows/host-threads'

function threadsIn(nodes: readonly Descendant[]): ThreadRef[] {
  return nodes.flatMap((node) => {
    if (!ElementApi.isElement(node)) return []
    const threadId = node.type === 'a' ? threadOfUrl(String(node.url)) : null
    return threadId ? [{ threadId, name: NodeApi.string(node) }] : threadsIn(node.children)
  })
}

export function goneThreadRefusal(markdown: string, wsId: string): string | undefined {
  const mentioned = threadsIn(chatMarkdownToValue(markdown))
  const gone = mentioned.find(({ threadId }) => isThreadGone(threadId, wsId))
  return gone && `“${gone.name}” was removed. Take it out of your message and send it again.`
}
