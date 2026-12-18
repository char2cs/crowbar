import type { Path } from 'platejs'
import type { Node } from '@/features/agent/transcript/plate/node'

export interface LeafDiff {
  path: Path
  prev: Node
  next: Node
}
