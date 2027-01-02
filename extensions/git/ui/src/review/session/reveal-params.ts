import type { FileReveal } from '@/review/scroll/file-reveal'

const KEY = 'file'

const ASKED = 'asked'

const PIECE_LENGTH = 128

const PIECES = new RegExp(`.{1,${PIECE_LENGTH}}`, 'g')

function keyOf(index: number): string {
  return index === 0 ? KEY : `${KEY}${index}`
}

function wordsOf(path: string): string {
  const bytes = new TextEncoder().encode(path)
  const binary = Array.from(bytes, (byte) => String.fromCharCode(byte)).join('')
  return btoa(binary).replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '')
}

function textOf(words: string): string {
  const binary = atob(words.replaceAll('-', '+').replaceAll('_', '/'))
  return new TextDecoder().decode(Uint8Array.from(binary, (char) => char.charCodeAt(0)))
}

function pathOf(params: Readonly<Record<string, string>>): string | undefined {
  const count = Object.keys(params).filter((key) => key.startsWith(KEY)).length
  if (count === 0) return undefined
  return textOf(Array.from({ length: count }, (_, index) => params[keyOf(index)]).join(''))
}

export function revealParams(path: string, asked: number): Record<string, string> {
  const pieces = wordsOf(path).match(PIECES) ?? []
  const named = Object.fromEntries(pieces.map((piece, index) => [keyOf(index), piece]))
  return { ...named, [ASKED]: String(asked) }
}

export function revealOf(params: Readonly<Record<string, string>>): FileReveal | undefined {
  const path = pathOf(params)
  return path ? { path, nonce: Number(params[ASKED] ?? 0) } : undefined
}
