'use client'

import type { MouseEvent } from 'react'
import { ChatsCircleIcon } from '@phosphor-icons/react'
import { NodeApi, type TLinkElement } from 'platejs'
import { PlateElement, type PlateElementProps } from 'platejs/react'
import { toast } from '@/features/window/stores/notice/toast-store'
import { openThread } from '@/features/window/lib/open-thread'
import { isThreadGone } from '@/features/window/space-rows/host-threads'

const ICON_SIZE = '1em'
const GONE = 'That thread was removed'

type ThreadMentionProps = PlateElementProps<TLinkElement> & { threadId: string; wsId: string }

function open(event: MouseEvent, threadId: string, wsId: string): void {
  event.preventDefault()
  event.stopPropagation()
  if (isThreadGone(threadId, wsId)) return void toast.info(GONE)
  openThread(threadId, wsId)
}

export function ThreadMention({ threadId, wsId, ...props }: ThreadMentionProps) {
  const { editor, element, children } = props
  const icon = <ChatsCircleIcon size={ICON_SIZE} aria-hidden />
  if (editor.api.isVoid(element)) {
    return (
      <PlateElement {...props} as="span">
        <span contentEditable={false} className="thread-ref">
          {icon}
          {NodeApi.string(element)}
        </span>
        {children}
      </PlateElement>
    )
  }
  const attributes = {
    ...props.attributes,
    href: element.url,
    onClick: (event: MouseEvent) => open(event, threadId, wsId),
  }
  return (
    <PlateElement {...props} as="a" className="thread-ref" attributes={attributes}>
      {icon}
      {children}
    </PlateElement>
  )
}
