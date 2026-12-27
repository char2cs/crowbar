export interface ReviewChanged {
  workspace: string
  marked?: Readonly<Record<string, string>>
  cleared?: readonly string[]
}
