export interface ShellMenuItem {
  id: string
  label: string
  separator?: boolean
  disabled?: boolean
  items?: ShellMenuItem[]
  onClick(): void
}
