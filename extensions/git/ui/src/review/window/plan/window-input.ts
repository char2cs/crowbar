export interface WindowInput {
  visible: { first: number; last: number }
  total: number
  materialized: readonly string[]
  paths: readonly string[]
  linesOf(path: string): number
  isViewed(path: string): boolean
}
