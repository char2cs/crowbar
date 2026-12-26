export interface DropRowDom<Row> {
  props(row: Row): Record<string, string | undefined>
  read(el: Element): Row | null
  readAll(selector: string, root?: ParentNode): Row[]
  elementFor(subject: { kind: string; id: string }, root?: ParentNode): HTMLElement | null
}
