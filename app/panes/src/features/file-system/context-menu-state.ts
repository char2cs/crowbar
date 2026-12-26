export interface ContextMenuState<T = unknown> {
  x?: number
  y?: number
  isOpen?: boolean
  position?: { x: number; y: number }
  data?: T | null
  path: string
  isDir: boolean
  isFile?: boolean
  name?: string
}
