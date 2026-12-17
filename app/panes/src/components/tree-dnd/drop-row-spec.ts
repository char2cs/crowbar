export interface DropRowSpec {
  kinds: Readonly<Record<string, string>>
  parentAttr: string
  strings?: Readonly<Record<string, string>>
  flags?: Readonly<Record<string, string>>
}
