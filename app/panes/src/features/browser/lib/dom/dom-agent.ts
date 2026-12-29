import { handsOff } from './guard/hands-off'
import { pageAgent } from './page-agent.js'
import { pointerAgent } from './pointer-agent.js'
import type { DomOp } from './dom-op'
import type { PointerOp } from './pointer-op.js'

const POINTER_OPS: readonly string[] = [
  'pick',
  'cancelPick',
  'resolve',
] as const satisfies readonly PointerOp[]

export function domAgentBody(op: DomOp | PointerOp, args: Record<string, unknown>): string {
  const call = `return run(${JSON.stringify(op)}, ${JSON.stringify(args)});`
  if (POINTER_OPS.includes(op)) {
    return `const base = (${pageAgent})();\nconst run = (${pointerAgent})(base);\n${call}`
  }
  return handsOff(`const run = (${pageAgent})();\n${call}`)
}
