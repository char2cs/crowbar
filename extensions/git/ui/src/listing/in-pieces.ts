const PIECE_LENGTH = 5_000

export function inPieces<T>(items: readonly T[]): T[][] {
  const count = Math.max(Math.ceil(items.length / PIECE_LENGTH), 1)
  return Array.from({ length: count }, (_, at) =>
    items.slice(at * PIECE_LENGTH, (at + 1) * PIECE_LENGTH),
  )
}
