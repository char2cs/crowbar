export interface Migrating {
  message: string
  step?: { index: number; total: number; name: string }
}
