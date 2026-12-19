import type { ToolCallBody } from '@/features/agent/api/row/tool-call-body'

const MCP = 'mcp'
const META = 'meta'

const FAMILIES = [
  'read',
  'search',
  'execute',
  'edit',
  'fetch',
  MCP,
  'subagent',
  'plan',
  META,
] as const

export type ToolFamily = (typeof FAMILIES)[number] | 'other'

const isFamily = (kind: string): kind is ToolFamily =>
  (FAMILIES as readonly string[]).includes(kind)

const OWN_SERVER = 'crowbar'

export function toolFamily(
  body: Pick<ToolCallBody, 'kind' | 'name' | 'mcpServer' | 'addressesScope'>,
): ToolFamily {
  const name = body.name ?? ''
  if (body.addressesScope) return META
  if (body.mcpServer === OWN_SERVER || name.startsWith(`mcp__${OWN_SERVER}__`)) return META
  if (body.mcpServer || name.startsWith('mcp__')) return MCP
  if (body.kind && isFamily(body.kind)) return body.kind
  return 'other'
}
