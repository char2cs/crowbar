import { describe, expect, it } from 'vitest'
import { toolFamily } from '@/features/agent/transcript/lib/tool/tool-family'

type Body = Parameters<typeof toolFamily>[0]

describe('toolFamily', () => {
  it.each<[string, Body, string]>([
    [
      'takes the family from the kind the descriptor mapped: read',
      { kind: 'read', name: 'Read' },
      'read',
    ],
    [
      'takes the family from the kind the descriptor mapped: execute',
      { kind: 'execute', name: 'Bash' },
      'execute',
    ],
    [
      'takes the family from the kind the descriptor mapped: subagent',
      { kind: 'subagent', name: 'Agent' },
      'subagent',
    ],
    [
      'takes the family from the kind the descriptor mapped: plan',
      { kind: 'plan', name: 'TaskUpdate' },
      'plan',
    ],
    ['reads an MCP call by its kind', { kind: 'mcp', name: 'mcp__echo__shout' }, 'mcp'],
    ['reads an MCP call by its server', { name: 'shout', mcpServer: 'echo' }, 'mcp'],
    ['reads an MCP call by its name', { name: 'mcp__echo__shout' }, 'mcp'],
    [
      "files Crowbar's own server by its tool name as meta",
      { kind: 'mcp', name: 'mcp__crowbar__set_chat_title' },
      'meta',
    ],
    [
      "files Crowbar's own server by its server as meta",
      { kind: 'mcp', mcpServer: 'crowbar', name: 'set_chat_title' },
      'meta',
    ],
    [
      'files a call that only addresses a subagent as meta',
      { kind: 'execute', name: 'wait', addressesScope: 'child-1' },
      'meta',
    ],
    ['calls a name it does not know other', { name: 'Frobnicate' }, 'other'],
    ['calls a kind it does not know other', { kind: 'ask', name: 'AskUserQuestion' }, 'other'],
  ])('%s', (_, body, family) => {
    expect(toolFamily(body)).toBe(family)
  })
})
