export interface WindowInput {
  visible: { first: number; last: number }
  total: number
  materialized: readonly string[]
  paths: readonly string[]
  lineCounts: Readonly<Record<string, number>>
  viewed?: ReadonlySet<string>
}
