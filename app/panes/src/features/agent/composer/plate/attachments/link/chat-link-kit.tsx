'use client'

import { LinkRules } from '@platejs/link'
import { isUrl } from 'platejs'
import { LinkPlugin } from '@platejs/link/react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/chat-link-kit.tsx
import { LinkFloatingToolbar } from '@/components/ui/link/link-floating-toolbar'
import { ChatLinkElement } from './chat-link-element'
import { ChatLinkElementStatic } from './chat-link-element-static'
=======
import { LinkFloatingToolbar } from '@/components/ui/link/link-floating-toolbar'
import { ChatLinkElement } from '@/features/agent/composer/plate/attachments/link/chat-link-element'
import { ChatLinkElementStatic } from '@/features/agent/composer/plate/attachments/link/chat-link-element-static'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/link/chat-link-kit.tsx

type RuleContext = Parameters<NonNullable<Parameters<typeof LinkRules.autolink>[0]['enabled']>>[0]

const outsideCode = (context: RuleContext) =>
  !context.editor.api.marks()?.code &&
  (context.getBlockTextBeforeSelection().split('`').length - 1) % 2 === 0

const inputRules = [
  LinkRules.markdown(),
  LinkRules.autolink({ variant: 'paste', enabled: outsideCode }),
  LinkRules.autolink({ variant: 'space', enabled: outsideCode }),
  LinkRules.autolink({ variant: 'break', enabled: outsideCode }),
]

const TRAILING_PUNCTUATION = /[.,:;!?*_~'"]$/
const allowedSchemes = ['http', 'https', 'mailto', 'tel', 'file']
const linksAsTyped = (text: string) => !TRAILING_PUNCTUATION.test(text) && isUrl(text)

export const ChatLinkKit = [
  LinkPlugin.configure({
    inputRules,
    options: { allowedSchemes, isUrl: linksAsTyped },
    render: { node: ChatLinkElement, afterEditable: () => <LinkFloatingToolbar /> },
  }),
]

export const ChatLinkKitStatic = [
  LinkPlugin.configure({
    inputRules,
    options: { allowedSchemes },
    render: { node: ChatLinkElementStatic },
  }),
]
