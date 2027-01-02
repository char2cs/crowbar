import type { ReactNode } from 'react'
import { type DecoratedRange, type NodeEntry, type Path, TextApi } from 'platejs'
import { createPlatePlugin } from 'platejs/react'

const LONG_WORD = 'long_word'
const PIECE_LENGTH = 2048
const LETTER = String.raw`[^\s\p{sc=Han}\p{sc=Hira}\p{sc=Kana}\p{sc=Thai}]`
const LONG_WORDS = new RegExp(`${LETTER}{${PIECE_LENGTH + 1},}`, 'gu')
const PIECES = new RegExp(`${LETTER}{1,${PIECE_LENGTH}}`, 'gu')

function pieceAt(path: Path, offset: number, piece: string) {
  const anchor = { path, offset }
  const focus = { path, offset: offset + piece.length }
  return { anchor, focus, [LONG_WORD]: true } as DecoratedRange
}

function piecesOf(path: Path, { 0: word, index: start }: RegExpExecArray): DecoratedRange[] {
  return [...word.matchAll(PIECES)].map(({ 0: piece, index }) =>
    pieceAt(path, start + index, piece),
  )
}

function pieces([node, path]: NodeEntry): DecoratedRange[] {
  if (!TextApi.isText(node) || node.text.length <= PIECE_LENGTH) return []
  return [...node.text.matchAll(LONG_WORDS)].flatMap((word) => piecesOf(path, word))
}

function LongWordPiece({ attributes, children }: { attributes: object; children: ReactNode }) {
  return (
    <span {...attributes} className="break-all [font-kerning:none]">
      {children}
      <wbr />
    </span>
  )
}

export const LongWordPlugin = createPlatePlugin({
  key: LONG_WORD,
  node: { isLeaf: true },
  decorate: ({ entry }) => pieces(entry),
}).withComponent(LongWordPiece)
