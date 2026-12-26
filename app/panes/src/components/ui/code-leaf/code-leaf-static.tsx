import { type SlateLeafProps, SlateLeaf } from 'platejs/static'

export const CODE_LEAF_CLASS =
  'whitespace-pre-wrap rounded-md bg-muted px-[0.3em] py-[0.2em] font-mono text-sm'

export function CodeLeafStatic(props: SlateLeafProps) {
  return <SlateLeaf {...props} as="code" className={CODE_LEAF_CLASS} />
}
