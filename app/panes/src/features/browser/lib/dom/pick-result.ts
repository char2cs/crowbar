interface PointerItem {
  s: string
  tag: string
  role: string
  name: string
  text: string
  r: number[]
  h: string
  i: number
}

export interface PickResult {
  kind: 'element' | 'region' | 'text' | 'multi'
  title: string
  url: string
  items: PointerItem[]
  more: number
  box: number[]
  quote?: string
}
