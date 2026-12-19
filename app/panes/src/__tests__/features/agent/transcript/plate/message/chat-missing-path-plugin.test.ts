import { createPlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { ChatMissingPathPlugin } from '@/features/agent/transcript/plate/message/chat-missing-path-plugin'

const editor = () =>
  createPlateEditor({
    plugins: [...chatComposerPlugins, ChatMissingPathPlugin],
    value: chatMarkdownToValue('one'),
  })

describe('ChatMissingPathPlugin', () => {
  it.each([
    ['a node that is there', [0], true],
    ['a path that is gone', [5], false],
  ])('answers for %s', (_, path, found) => {
    expect(editor().api.node(path) !== undefined).toBe(found)
  })
})
