import { convertNodesSerialize, type MdRules } from '@platejs/markdown'

type CellRule = NonNullable<MdRules['td']>
type Serialize = NonNullable<CellRule['serialize']>
type Cell = Parameters<Serialize>[0] & { children: { type?: string }[] }

const LINE_BREAK = { type: 'html', value: '<br/>' }

type Line = Cell['children']

const addToRun = (runs: Line[], child: Line[number]): Line[] => {
  const last = runs.at(-1)
  const startsLine = !last || (child.type === 'p' && last.at(-1)?.type === 'p')
  return startsLine ? [...runs, [child]] : [...runs.slice(0, -1), [...last, child]]
}

const serialize: Serialize = (node, options) => {
  const lines = (node as Cell).children
    .reduce(addToRun, [])
    .map((run) =>
      convertNodesSerialize(run as Parameters<typeof convertNodesSerialize>[0], options),
    )
  const children = lines.flatMap((line, index) => (index === 0 ? line : [LINE_BREAK, ...line]))
  return { type: 'tableCell', children } as ReturnType<Serialize>
}

export const tableMarkdownRules: MdRules = { td: { serialize }, th: { serialize } }
