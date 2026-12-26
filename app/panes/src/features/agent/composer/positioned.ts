export interface Positioned<T> {
  position: number
  item: T
}

export function positioned<T>(items: readonly T[]): Positioned<T>[] {
  return items.map((item, position) => ({ position, item }))
}
