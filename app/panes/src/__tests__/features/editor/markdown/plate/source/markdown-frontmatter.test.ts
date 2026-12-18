import { describe, expect, it } from 'vitest'
import {
  joinFrontmatter,
  splitFrontmatter,
} from '@/features/editor/markdown/plate/source/markdown-frontmatter'
import {
  parseMarkdown,
  plateValueToMarkdown,
} from '@/features/editor/markdown/plate/source/markdown-serialization'

function expectRoundTrip(md: string) {
  const { frontmatter, body } = splitFrontmatter(md)
  expect(joinFrontmatter(frontmatter, body)).toBe(md)
}

describe('splitFrontmatter / joinFrontmatter', () => {
  it.each([
    [
      'a document with no frontmatter',
      '# Hello\n\nJust a normal document.\n',
      '',
      '# Hello\n\nJust a normal document.\n',
    ],
    [
      'normal frontmatter, absorbing the blank separator line into frontmatter',
      '---\ntitle: Plate Live Check\ntags: [verification, markdown]\n---\n\n# Body\n',
      '---\ntitle: Plate Live Check\ntags: [verification, markdown]\n---\n\n',
      '# Body\n',
    ],
    [
      'multiple blank lines after the closing delimiter, absorbed into frontmatter',
      '---\ntitle: Doc\n---\n\n\n# Body\n',
      '---\ntitle: Doc\n---\n\n\n',
      '# Body\n',
    ],
    [
      'frontmatter containing blank lines and [brackets], with no blank separator after the close',
      '---\ntitle: Test\n\ntags: [a, b, c]\nempty:\n---\nBody text follows immediately.\n',
      '---\ntitle: Test\n\ntags: [a, b, c]\nempty:\n---\n',
      'Body text follows immediately.\n',
    ],
    [
      'a mid-document --- thematic break, which is not frontmatter',
      '# Title\n\nSome text.\n\n---\n\nMore text after a thematic break.\n',
      '',
      '# Title\n\nSome text.\n\n---\n\nMore text after a thematic break.\n',
    ],
    [
      'a mid-body thematic break after real frontmatter, which is left alone',
      '---\ntitle: Doc\n---\n\nIntro paragraph.\n\n---\n\nSection after a thematic break.\n',
      '---\ntitle: Doc\n---\n\n',
      'Intro paragraph.\n\n---\n\nSection after a thematic break.\n',
    ],
    [
      'a document starting with --- but with no closing delimiter, which has no frontmatter',
      '---\ntitle: Unterminated\n\nThis never closes.\n',
      '',
      '---\ntitle: Unterminated\n\nThis never closes.\n',
    ],
    [
      'a ... closing delimiter',
      '---\ntitle: Doc\n...\nBody.\n',
      '---\ntitle: Doc\n...\n',
      'Body.\n',
    ],
    [
      'CRLF line endings, absorbing the blank separator without corrupting them',
      '---\r\ntitle: CRLF Doc\r\ntags: [x, y]\r\n---\r\n\r\n# Body\r\n',
      '---\r\ntitle: CRLF Doc\r\ntags: [x, y]\r\n---\r\n\r\n',
      '# Body\r\n',
    ],
    [
      'a document mixing LF and CRLF line endings',
      '---\ntitle: x\r\n---\r\n\r\n# Body\r\n',
      '---\ntitle: x\r\n---\r\n\r\n',
      '# Body\r\n',
    ],
    [
      'a document starting CRLF and continuing LF',
      '---\r\ntitle: x\n---\n\n# Body\n',
      '---\r\ntitle: x\n---\n\n',
      '# Body\n',
    ],
    [
      'frontmatter behind a UTF-8 BOM, keeping the BOM in the output',
      '﻿---\ntitle: BOM Doc\n---\n\n# Body\n',
      '﻿---\ntitle: BOM Doc\n---\n\n',
      '# Body\n',
    ],
    [
      'a BOM document with no frontmatter, without losing the BOM',
      '﻿# Hello\n\nNo frontmatter here.\n',
      '',
      '﻿# Hello\n\nNo frontmatter here.\n',
    ],
    [
      'a whitespace-only separator line after the closing delimiter',
      '---\ntitle: Doc\n---\n   \n# Body\n',
      '---\ntitle: Doc\n---\n   \n',
      '# Body\n',
    ],
    [
      'mixed empty and whitespace-only separator lines',
      '---\ntitle: Doc\n---\n\n\t\n  \n# Body\n',
      '---\ntitle: Doc\n---\n\n\t\n  \n',
      '# Body\n',
    ],
    ['an empty document', '', '', ''],
  ])('splits and rejoins %s', (_label, md, expectedFrontmatter, expectedBody) => {
    expectRoundTrip(md)
    expect(splitFrontmatter(md)).toEqual({ frontmatter: expectedFrontmatter, body: expectedBody })
  })

  it('joinFrontmatter returns body unchanged when frontmatter is empty', () => {
    expect(joinFrontmatter('', 'body only\n')).toBe('body only\n')
  })

  it('preserves the frontmatter/body blank separator across a full Plate editor round trip', () => {
    const md =
      '---\ntitle: Plate Live Check\ntags: [verification, markdown]\n---\n\n' +
      '# Heading\n\nSome **bold** text.\n'
    const { frontmatter, body } = splitFrontmatter(md)
    const roundTrippedBody = plateValueToMarkdown(parseMarkdown(body).value)
    expect(roundTrippedBody).toBe(body)
    expect(joinFrontmatter(frontmatter, roundTrippedBody)).toBe(md)
  })
})
