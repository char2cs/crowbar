interface ListItem {
  text: string
  checked: boolean | null
}

export type MarkdownBlock =
  | { kind: 'heading'; level: number; text: string }
  | { kind: 'code'; text: string }
  | { kind: 'quote'; text: string }
  | { kind: 'list'; ordered: boolean; items: ListItem[] }
  | { kind: 'rule' }
  | { kind: 'paragraph'; text: string }
