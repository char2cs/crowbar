interface HastText {
  type: 'text'
  value: string
}

interface HastElement {
  type: 'element'
  tagName: 'span'
  properties: { className: string[] }
  children: HastText[]
}

export interface HastRoot {
  type: 'root'
  children: (HastElement | HastText)[]
}
