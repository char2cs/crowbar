import type { TLinkElement } from 'platejs'

export interface ThreadRef {
  threadId: string
  name: string
}

const REF_ROOT = 'chats'
const REF_URL = /^chats\/([A-Za-z0-9_-]+)$/
const REF_LINK = /(?<![!\\])\[((?:\\.|[^\\\]\n])+)\]\(chats\/[A-Za-z0-9_-]+\)/g
const ESCAPED_MARK = /\\([!-/:-@[-`{-~])/g

export function threadOfUrl(url: string): string | null {
  return REF_URL.exec(url)?.[1] ?? null
}

export function threadRefNode({ threadId, name }: ThreadRef): TLinkElement {
  return { type: 'a', url: `${REF_ROOT}/${threadId}`, children: [{ text: name }] }
}

export function withThreadNames(markdown: string): string {
  return markdown.replace(REF_LINK, (_, name: string) => name.replace(ESCAPED_MARK, '$1'))
}
