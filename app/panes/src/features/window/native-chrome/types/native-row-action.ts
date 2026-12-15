export type NativeRowAction = {
  id: string
  title: string
  icon: string
  destructive: boolean
  confirm: { title: string; message: string } | null
}
