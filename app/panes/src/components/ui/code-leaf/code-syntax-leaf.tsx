import type { TCodeSyntaxLeaf } from 'platejs'
import { type PlateLeafProps, PlateLeaf } from 'platejs/react'

export function CodeSyntaxLeaf(props: PlateLeafProps<TCodeSyntaxLeaf>) {
  const tokenClassName = props.leaf.className as string

  return <PlateLeaf className={tokenClassName} {...props} />
}
