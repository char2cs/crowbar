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

const SEQUENCES = [
  '(tm)',
  '<=>',
  '<->',
  '-->',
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
  SEQUENCES.map((sequence) => sequence.replace(/[|().+]/g, '\\$&')).join('|'),
  'g',
)

const VERBATIM_ELEMENTS = new Set<string>([
  KEYS.codeBlock,
  KEYS.codeLine,
  KEYS.link,
  KEYS.equation,
  KEYS.inlineEquation,
])

const VERBATIM_MARKS = [KEYS.code, KEYS.kbd]

function insideVerbatim(editor: SlateEditor, path: Path) {
  for (const [node] of NodeApi.ancestors(editor, path)) {
    if (!ElementApi.isElement(node)) continue
    if (VERBATIM_ELEMENTS.has(node.type) || editor.api.isVoid(node)) return true
  }
  return false
}

function ligatureRange(path: Path, start: number, end: number) {
  const range = {
    anchor: { path, offset: start },
    focus: { path, offset: end },
    [TYPOGRAPHIC_LIGATURE]: true,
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
    const end = match.index + match[0].length
    return isReserved(match.index, end) ? [] : [ligatureRange(path, match.index, end)]
  })
}

function TypographicLigatureLeaf(props: PlateLeafProps) {
  return (
    <PlateLeaf {...props}>
      <span className="typographic-ligature" data-typographic-ligature="">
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
