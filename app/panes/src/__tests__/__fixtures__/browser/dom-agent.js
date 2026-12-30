import { handsOffAgent } from '@/features/browser/hands-off-agent.js'
import { pageAgent } from '@/features/browser/page-agent.js'
import { pointerAgent } from '@/features/browser/pointer-agent.js'

const POINTER_OPS = ['pick', 'cancelPick', 'resolve']

export function domAgentBody(op, args) {
  const call = `return run(${JSON.stringify(op)}, ${JSON.stringify(args)});`
  if (POINTER_OPS.includes(op)) {
    return `const base = (${pageAgent})();\nconst run = (${pointerAgent})(base);\n${call}`
  }
  return `(${handsOffAgent})();\nconst run = (${pageAgent})();\n${call}`
}
