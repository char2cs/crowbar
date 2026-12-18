import { pageAgent } from './page-agent.js'
import { pointerAgent } from '../pointer/pointer-agent.js'
import type { DomOp } from './dom-op'
import type { PointerOp } from '../pointer/pointer-op'

const POINTER_OPS: ReadonlySet<string> = new Set<PointerOp>(['pick', 'cancelPick', 'resolve'])

export function domAgentBody(op: DomOp | PointerOp, args: Record<string, unknown>): string {
  const call = `return run(${JSON.stringify(op)}, ${JSON.stringify(args)});`
  if (POINTER_OPS.has(op)) {
    return `const base = (${pageAgent})();\nconst run = (${pointerAgent})(base);\n${call}`
  }
  return `const run = (${pageAgent})();\n${call}`
}
