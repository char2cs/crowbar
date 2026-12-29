import { handsOffAgent } from './hands-off-agent.js'

export function handsOff(body: string): string {
  return `(${handsOffAgent})();\n${body}`
}
