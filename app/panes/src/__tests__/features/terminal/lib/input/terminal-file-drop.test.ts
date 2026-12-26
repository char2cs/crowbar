import { describe, expect, it } from 'vitest'
import { formatDroppedPathsForTerminal } from '@/features/terminal/lib/input/terminal-file-drop'

describe('formatDroppedPathsForTerminal', () => {
  it.each([
    [
      'formats dropped paths for insertion into a shell prompt',
      ['file:///Users/test/My%20Image.png', '/Users/test/project/file.ts'],
      '"/Users/test/My Image.png" /Users/test/project/file.ts ',
    ],
    ['drops unsupported payload entries', ['https://example.com', 'relative/path.ts'], ''],
  ])('%s', (_case, paths, expected) => {
    expect(formatDroppedPathsForTerminal(paths)).toBe(expected)
  })
})
