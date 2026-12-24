import { convertNodesSerialize, type MdRules } from '@platejs/markdown'

type CellRule = NonNullable<MdRules['td']>
type Serialize = NonNullable<CellRule['serialize']>
type Cell = Parameters<Serialize>[0] & { children: { type?: string }[] }

const LINE_BREAK = { type: 'html', value: '<br/>' }

function paragraphRuns(children: Cell['children']): Cell['children'][] {
  const runs: Cell['children'][] = []
  children.forEach((child, index) => {
    const startsLine = child.type === 'p' && children[index - 1]?.type === 'p'
    if (index === 0 || startsLine) runs.push([])
    runs[runs.length - 1].push(child)
  })
  return runs
}

const serialize: Serialize = (node, options) => {
  const lines = paragraphRuns((node as Cell).children).map((run) =>
    convertNodesSerialize(run as Parameters<typeof convertNodesSerialize>[0], options),
  )
  const children = lines.flatMap((line, index) => (index === 0 ? line : [LINE_BREAK, ...line]))
  return { type: 'tableCell', children } as ReturnType<Serialize>
}

export const tableMarkdownRules: MdRules = { td: { serialize }, th: { serialize } }
