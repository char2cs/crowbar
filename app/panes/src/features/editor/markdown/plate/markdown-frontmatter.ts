const BOM = '﻿'

function stripTrailingWhitespace(line: string): string {
  return line.replace(/[ \t\r]+$/, '')
}

function isOpenDelimiterLine(line: string): boolean {
  return stripTrailingWhitespace(line) === '---'
}

function isCloseDelimiterLine(line: string): boolean {
  const trimmed = stripTrailingWhitespace(line)
  return trimmed === '---' || trimmed === '...'
}

function isBlankLine(line: string): boolean {
  return /^[ \t\r]*$/.test(line)
}

interface Line {
  start: number
  end: number
  next: number
}

function lineAt(md: string, from: number): Line {
  const eol = /\r\n|\n|\r/g
  eol.lastIndex = from
  const match = eol.exec(md)
  if (!match) return { start: from, end: md.length, next: md.length }
  return { start: from, end: match.index, next: match.index + match[0].length }
}

function nextBlankSeparator(md: string, at: number): number | null {
  const separator = lineAt(md, at)
  if (separator.next === separator.end) return null
  if (!isBlankLine(md.slice(separator.start, separator.end))) return null
  return separator.next
}

function blockEndAfter(md: string, closing: Line): number {
  let blockEnd = closing.next
  while (blockEnd < md.length) {
    const next = nextBlankSeparator(md, blockEnd)
    if (next === null) break
    blockEnd = next
  }
  return blockEnd
}

function findClosingLine(md: string, from: number): Line | null {
  let cursor = from
  while (cursor < md.length) {
    const line = lineAt(md, cursor)
    if (isCloseDelimiterLine(md.slice(line.start, line.end))) return line
    if (line.next === line.end) return null
    cursor = line.next
  }
  return null
}

export function splitFrontmatter(md: string): { frontmatter: string; body: string } {
  const none = { frontmatter: '', body: md }

  const opening = lineAt(md, md.startsWith(BOM) ? BOM.length : 0)
  if (!isOpenDelimiterLine(md.slice(opening.start, opening.end))) return none
  if (opening.next === opening.end) return none

  const closing = findClosingLine(md, opening.next)
  if (!closing) return none
  const blockEnd = blockEndAfter(md, closing)
  return { frontmatter: md.slice(0, blockEnd), body: md.slice(blockEnd) }
}

export function joinFrontmatter(frontmatter: string, body: string): string {
  if (frontmatter === '') return body
  return frontmatter + body
}
