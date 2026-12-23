'use client'

import {
  type DecoratedRange,
  ElementApi,
  KEYS,
  NodeApi,
  type NodeEntry,
  type Path,
  type SlateEditor,
  TextApi,
} from 'platejs'
import type { PlateLeafProps } from 'platejs/react'
import { createPlatePlugin, PlateLeaf } from 'platejs/react'

type ReservedSpans = (text: string) => { start: number; end: number }[]

const TYPOGRAPHIC_LIGATURE = 'typographic_ligature'

const DASH = '-'

const SEQUENCES = [
  '(tm)',
  '<=>',
  '<->',
  `${DASH}${DASH}>`,
  '==>',
  '|->',
  '(c)',
  '...',
  '->',
  '<-',
  '=>',
  '!=',
  '>=',
  '<=',
  '~=',
  '+-',
]

const SEQUENCE_PATTERN = new RegExp(
  SEQUENCES.map((sequence) => sequence.replace(/[\\|().+]/g, '\\$&')).join('|'),
  'g',
)

const VERBATIM_ELEMENTS: readonly string[] = [
  KEYS.codeBlock,
  KEYS.codeLine,
  KEYS.link,
  KEYS.equation,
  KEYS.inlineEquation,
] as const

const VERBATIM_MARKS = [KEYS.code, KEYS.kbd]

function insideVerbatim(editor: SlateEditor, path: Path) {
  for (const [node] of NodeApi.ancestors(editor, path)) {
    if (!ElementApi.isElement(node)) continue
    if (VERBATIM_ELEMENTS.includes(node.type) || editor.api.isVoid(node)) return true
  }
  return false
}

const PIECES = {
  glyph: { className: 'typographic-ligature', marker: 'data-typographic-ligature' },
  joiner: { className: 'typographic-joiner', marker: 'data-typographic-joiner' },
}

type Piece = keyof typeof PIECES

function pieceRange(path: Path, start: number, end: number, piece: Piece) {
  const range = {
    anchor: { path, offset: start },
    focus: { path, offset: end },
    [TYPOGRAPHIC_LIGATURE]: piece,
  }
  return range as DecoratedRange
}

function typographicDecorations(
  editor: SlateEditor,
  [node, path]: NodeEntry,
  reservedSpans: ReservedSpans,
): DecoratedRange[] {
  if (!TextApi.isText(node) || !node.text) return []
  if (VERBATIM_MARKS.some((mark) => node[mark])) return []
  if (insideVerbatim(editor, path)) return []
  const reserved = reservedSpans(node.text)
  const isReserved = (start: number, end: number) =>
    reserved.some((token) => start < token.end && token.start < end)
  return [...node.text.matchAll(SEQUENCE_PATTERN)].flatMap((match) => {
    const start = match.index
    const end = start + match[0].length
    if (isReserved(start, end)) return []
    const glyph = pieceRange(path, start, end, 'glyph')
    const joinsSpace = node.text[start - 1] === ' ' && !isReserved(start - 1, start)
    return joinsSpace ? [pieceRange(path, start - 1, start, 'joiner'), glyph] : [glyph]
  })
}

function TypographicLigatureLeaf(props: PlateLeafProps) {
  const { className, marker } = PIECES[props.leaf[TYPOGRAPHIC_LIGATURE] as Piece]
  return (
    <PlateLeaf {...props}>
      <span className={className} {...{ [marker]: '' }}>
        {props.children}
      </span>
    </PlateLeaf>
  )
}

const noReservedSpans: ReservedSpans = () => []

export const TypographicLigaturePlugin = createPlatePlugin({
  key: TYPOGRAPHIC_LIGATURE,
  node: { isLeaf: true },
  options: { reservedSpans: noReservedSpans },
  decorate: ({ editor, entry, getOption }) =>
    typographicDecorations(editor, entry, getOption('reservedSpans')),
}).withComponent(TypographicLigatureLeaf)
