import { describe, expect, it } from 'vitest'
import { slashCommand } from '@/features/agent/transcript/lib/payload/slash-command'

describe('slashCommand', () => {
  it.each([
    ['a bare command', '/compact', { command: '/compact', args: '' }],
    ['a command with arguments', '/model opus', { command: '/model', args: 'opus' }],
    ['a command with padded arguments', '  /model   opus  ', { command: '/model', args: 'opus' }],
    ['a namespaced command', '/plugin:run now', { command: '/plugin:run', args: 'now' }],
    ['a command whose arguments span lines', '/note a b', { command: '/note', args: 'a b' }],
    ['plain prose', 'hello /compact', undefined],
    ['a path', '/usr/bin', undefined],
    ['a slash alone', '/', undefined],
    ['a command that starts with a digit', '/1abc', undefined],
  ])('reads %s', (_, text, expected) => {
    expect(slashCommand(text)).toEqual(expected)
  })
})
