export interface RetentionInputs {
  active: string | null
  existing: ReadonlySet<string>
  paneIds: readonly string[]
  viewIds: ReadonlySet<string>
}
