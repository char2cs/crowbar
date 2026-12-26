import { cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'

afterEach(cleanup)

const ligatures = (root: HTMLElement) =>
  [...root.querySelectorAll('[data-typographic-ligature]')].map((el) => el.textContent)

const joiners = (root: HTMLElement) =>
  [...root.querySelectorAll('[data-typographic-joiner]')].map((el) => el.textContent)

const drawStatic = (markdown: string) =>
  render(<MarkdownMessageStatic>{markdown}</MarkdownMessageStatic>).container

const drawLive = (markdown: string) =>
  render(<MarkdownMessage settled>{markdown}</MarkdownMessage>).container

describe.each([
  ['a settled message', drawStatic],
  ['a live message', drawLive],
])('typographic ligatures in %s', (_, draw) => {
  it.each([
    ['->'],
    ['<-'],
    ['<->'],
    ['=>'],
    ['<=>'],
    ['-->'],
    ['==>'],
    ['|->'],
    ['!='],
    ['>='],
    ['<='],
    ['~='],
    ['+-'],
    ['...'],
    ['(c)'],
    ['(tm)'],
  ])('marks exactly the characters of %s and leaves the text as typed', (sequence) => {
    const root = draw(`before ${sequence} after`)
    expect(ligatures(root)).toEqual([sequence])
    expect(root.textContent).toContain(`before ${sequence} after`)
  })

  it.each([
    ['<=>', ['<=>']],
    ['<->', ['<->']],
    ['-->', ['-->']],
    ['==>', ['==>']],
    ['|->', ['|->']],
    ['--->', ['-->']],
    ['<-->', ['<-', '->']],
    ['->->', ['->', '->']],
    ['<=<=', ['<=', '<=']],
    ['!==', ['!=']],
    ['wait....', ['...']],
    ['(tm)(c)', ['(tm)', '(c)']],
    ['(cm) (t) --', []],
  ])('takes the longest sequence first in %s', (text, expected) => {
    expect(ligatures(draw(`x ${text} y`))).toEqual(expected)
  })

  it.each([
    ['m |-> n', [' ']],
    ['a -> b <- c', [' ', ' ']],
    ['x->y', []],
    ['wait.... done', []],
  ])('binds the space before each sequence in %s to it', (text, expected) => {
    const root = draw(text)
    expect(joiners(root)).toEqual(expected)
    expect(root.textContent).toContain(text)
  })

  it.each([
    ['inline code', 'run `a -> b` then go -> home', ['->']],
    ['a fenced code block', '```\na -> b != c\n```', []],
    ['a link', '[go -> there](https://example.com/a->b) and back <- here', ['<-']],
    ['a bare URL', 'see https://example.com/a...b', []],
    ['an image', '![a -> b](https://example.com/a->b.png)', []],
    ['a raw HTML block', '<div>a -> b</div>', []],
  ])('marks nothing inside %s', (_label, markdown, expected) => {
    expect(ligatures(draw(markdown))).toEqual(expected)
  })
})
