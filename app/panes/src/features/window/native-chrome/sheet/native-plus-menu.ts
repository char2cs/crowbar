export type NativePlusMenu = {
  open: boolean
  title: string
  items: {
    id: string
    title: string
    icon: string
    hint: string | null
    divider: boolean
  }[]
}
