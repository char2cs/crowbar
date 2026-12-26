import { ElementApi, TextApi, type DecoratedRange } from 'platejs'
import type { PlateLeafProps } from 'platejs/react'
import { createPlatePlugin, PlateLeaf } from 'platejs/react'
import { TypographicLigaturePlugin } from '@/components/editor/plugins/basic/typographic-ligature-kit'

const CHIP = 'chip'
const SLASH = 'slash'

const TOKENS = [
  { kind: SLASH, pattern: /(?<=^|\s)\/[A-Za-z][\w:-]*(?![\w/:-])(?!\.\w)/g },
  { kind: 'ref', pattern: /(?<=^|\s)@[\w./-]+/g },
] as const

function chipTokens(text: string) {
  return TOKENS.flatMap(({ kind, pattern }) =>
    [...text.matchAll(pattern)].map((m) => ({
      kind,
      start: m.index,
      end: m.index + m[0].length,
    })),
  )
}

function ChipLeaf(props: PlateLeafProps) {
  const kind = (props.leaf as unknown as Record<string, unknown>)[CHIP]
  return (
    <PlateLeaf {...props}>
      <span className={kind === SLASH ? 'composer-slash' : 'composer-ref'} data-chip={`${kind}`}>
        {props.children}
      </span>
    </PlateLeaf>
  )
}

export const ChatComposerChipPlugin = createPlatePlugin({
  key: CHIP,
  node: { isLeaf: true },
  plugins: [TypographicLigaturePlugin.configure({ options: { reservedSpans: chipTokens } })],
  decorate: ({ editor, entry: [node, path] }) => {
    if (!TextApi.isText(node) || !node.text) return []
    const parent = editor.api.parent(path)?.[0]
    const inParagraph = ElementApi.isElement(parent) && parent.type === 'p'
    if (!inParagraph) return []
    return chipTokens(node.text).map(
      ({ kind, start, end }) =>
        ({
          anchor: { path, offset: start },
          focus: { path, offset: end },
          [CHIP]: kind,
        }) as DecoratedRange,
    )
  },
}).withComponent(ChipLeaf)
