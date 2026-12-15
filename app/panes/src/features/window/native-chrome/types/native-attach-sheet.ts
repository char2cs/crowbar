export type NativeAttachSheet = {
  open: boolean
  title: string
  note: string
  sources: { id: string; title: string; icon: string }[]
  files: {
    id: string
    name: string
    detail: string
    status: 'uploading' | 'done' | 'bad'
    percent: number | null
    canRetry: boolean
  }[]
  hint: string | null
  attachLabel: string
  canAttach: boolean
}
