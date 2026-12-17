export function required<T>(value: T | null | undefined, what: string): T {
  if (value === null || value === undefined) throw new Error(`missing markdown dependency: ${what}`)
  return value
}
