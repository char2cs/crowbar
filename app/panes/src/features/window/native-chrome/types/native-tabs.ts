export type NativeTabs = {
  tabs: {
    id: string
    title: string
    kind: 'file' | 'preview' | 'terminal' | 'review' | 'diff' | 'browser' | 'newTab'
    path: string | null
    active: boolean
    dirty: boolean
    closable: boolean
  }[]
  newTabActions: { id: string; title: string; icon: string }[]
}
