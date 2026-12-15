import { beforeEach, describe, expect, it } from 'vitest'
import {
  requestExcalidrawEdit,
  useExcalidrawEditRequests,
} from '@/features/agent/composer/lib/excalidraw-edit-requests'
import type { ParsedExcalidrawScene } from '@/features/agent/composer/plate/attachments/excalidraw-scene'

const scene = (id: string): ParsedExcalidrawScene => ({ elements: [{ id }], appState: {} })

beforeEach(() => useExcalidrawEditRequests.setState({ requests: {} }))

describe('requestExcalidrawEdit', () => {
  it.each([
    ['a chat holds its request', [['c1', 'a']], { c1: scene('a') }],
    [
      'each chat holds its own',
      [
        ['c1', 'a'],
        ['c2', 'b'],
      ],
      { c1: scene('a'), c2: scene('b') },
    ],
    [
      'a new request replaces the old one',
      [
        ['c1', 'a'],
        ['c1', 'b'],
      ],
      { c1: scene('b') },
    ],
  ] as const)('%s', (_name, asked, held) => {
    for (const [chat, id] of asked) requestExcalidrawEdit(chat, scene(id))
    expect(useExcalidrawEditRequests.getState().requests).toEqual(held)
  })
})
