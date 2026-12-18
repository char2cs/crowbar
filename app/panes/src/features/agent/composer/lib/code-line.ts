export interface CodeLine {
  text: string
  key?: string
  tone?: 'del' | 'add' | 'ctx'
  n?: number
  mark?: [number, number]
  cut?: boolean
}
