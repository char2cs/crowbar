import script from './page-agent.js?raw'
import pointerScript from './pointer-agent.js?raw'
import type { DomOp } from './dom-op'
import type { PointerOp } from './pointer-op'

const POINTER_OPS: ReadonlySet<string> = new Set<PointerOp>(['pick', 'cancelPick', 'resolve'])

export function domAgentBody(op: DomOp | PointerOp, args: Record<string, unknown>): string {
  const call = `return run(${JSON.stringify(op)}, ${JSON.stringify(args)});`
  if (POINTER_OPS.has(op)) {
    return `const base = (${script})();\nconst run = (${pointerScript})(base);\n${call}`
  }
  return `const run = (${script})();\n${call}`
}
