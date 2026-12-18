import { describe, expect, it } from 'vitest'
import { subagentAction } from '@/features/agent/hooks/work/use-subagent-action'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'

function tool(id: string, fields: Partial<ToolItem>): ToolItem {
  return {
    kind: 'tool',
    id: `t:${id}`,
    seq: 1,
    at: 'x',
    name: 'Read',
    family: 'read',
    status: 'ok',
    body: {},
    ...fields,
  } as ToolItem
}

function feedWith(tools: ToolItem[]): ChatFeed {
  const feed = emptyFeed()
  const items = new Map(tools.map((item) => [item.id, item]))
  return {
    ...feed,
    items: items as unknown as ChatFeed['items'],
    scoped: { s1: tools.map((item) => item.id) },
  }
}

describe('subagentAction', () => {
  it.each([
    ['no scope', undefined],
    ['a scope with no tools', 's2'],
  ])('says it is thinking for %s', (_name, scope) => {
    expect(subagentAction(feedWith([tool('a', {})]), scope)).toBe('Thinking…')
  })

  it('says it is thinking before the feed is loaded', () => {
    expect(subagentAction(undefined, 's1')).toBe('Thinking…')
  })

  it('skips meta and plan tools', () => {
    const feed = feedWith([tool('a', { family: 'meta' }), tool('b', { family: 'plan' })])
    expect(subagentAction(feed, 's1')).toBe('Thinking…')
  })

  it('names the tool that is still running over a newer finished one', () => {
    const feed = feedWith([tool('a', { status: 'running' }), tool('b', {})])
    expect(subagentAction(feed, 's1')).not.toBe('Thinking…')
  })
})
