import type { InlineNode } from './inline-node'

const INLINE_PATTERN =
  /`([^`]+)`|\*\*([^*]+)\*\*|~~([^~]+)~~|\*([^*\s][^*]*)\*|_([^_\s][^_]*)_|\[([^\]]+)\]\(([^)\s]+)\)/g

const TEXT = 'text'

const SAFE_HREF = /^(https?:|mailto:)/i

const CODE_GROUP = 1

const STRONG_GROUP = 2

const STRIKE_GROUP = 3

const STAR_EMPHASIS_GROUP = 4

const UNDERSCORE_EMPHASIS_GROUP = 5

const LINK_TEXT_GROUP = 6

const LINK_HREF_GROUP = 7

function linkNode(text: string, href: string): InlineNode {
  return SAFE_HREF.test(href) ? { kind: 'link', text, href } : { kind: TEXT, text }
}

function nodeOf(match: RegExpMatchArray): InlineNode {
  if (match[CODE_GROUP]) return { kind: 'code', text: match[CODE_GROUP] }
  if (match[STRONG_GROUP]) return { kind: 'strong', text: match[STRONG_GROUP] }
  if (match[STRIKE_GROUP]) return { kind: 'strike', text: match[STRIKE_GROUP] }
  const emphasis = match[STAR_EMPHASIS_GROUP] || match[UNDERSCORE_EMPHASIS_GROUP]
  if (emphasis) return { kind: 'emphasis', text: emphasis }
  return linkNode(match[LINK_TEXT_GROUP], match[LINK_HREF_GROUP])
}

export function parseInline(text: string): InlineNode[] {
  const matches = [...text.matchAll(INLINE_PATTERN)]
  const ends = matches.map((match) => (match.index ?? 0) + match[0].length)
  const pieces = matches.flatMap((match, index): InlineNode[] => {
    const before = text.slice(index === 0 ? 0 : ends[index - 1], match.index)
    const node = nodeOf(match)
    return before ? [{ kind: TEXT, text: before }, node] : [node]
  })
  const tail = text.slice(ends.at(-1) ?? 0)
  return tail ? [...pieces, { kind: TEXT, text: tail }] : pieces
}
