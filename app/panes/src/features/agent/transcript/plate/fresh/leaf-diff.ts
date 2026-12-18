import type { Path } from 'platejs'
import type { Node } from '@/features/agent/transcript/plate/message/node'

export interface LeafDiff {
  path: Path
  prev: Node
  next: Node
}
