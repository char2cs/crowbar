import type { MarkerKind } from '@/features/agent/api/row/marker-kind'
import type { ToolCallBody } from '@/features/agent/api/row/tool-call-body'
import type { AskBody } from '@/features/agent/api/choice/ask-body'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import type { MoveBody } from '@/features/agent/api/chat/move-body'

export interface RowBodies {
  user_message: {
    requestId?: string
    text: string
    origin: 'crowbar' | 'provider' | 'harness' | 'note'
    delivery?: 'restart' | 'api' | 'type'
    runnerId?: string
    retryOf?: string
  }
  turn_started: {
    requestId?: string
    runnerId?: string
    provider?: string
    sessionId?: string
  }
  prompt_settled: { requestId: string; consumed: boolean; reason: string }
  turn_ended: {
    status: 'done' | 'interrupted'
    reason?: string
    runnerId?: string
    effort?: string
    diff?: string
  }
  turn_failed: { reason: string; detail?: string; kind?: string }
  session_bound: { provider: string; sessionId: string; cause: string }
  session_lost: { provider: string; sessionId: string; reason: string; movedTo?: string }
  runner_started: {
    runnerId: string
    provider: string
    terminalSession: string
    launchModel: string
    launchEffort: string
    launchPermissionLevel: string
    resumeSessionId: string
  }
  runner_exited: { runnerId: string; reason: string; exitCode: number; detail?: string }
  assistant_text: {
    messageId: string
    index: number
    final?: boolean
    text: string
    phase?: '' | 'commentary'
    reply?: string
  }
  reasoning: { messageId?: string; text: string }
  marker: { kind: MarkerKind; detail?: string; owner?: string; records?: string[] }
  tool_call: ToolCallBody
  ask: AskBody
  ask_resolved: {
    askId: string
    resolution: 'answered' | 'proceeded' | 'refused' | 'abandoned'
    optionIds?: string[]
  }
  subagent: {
    phase: 'start' | 'stop' | 'bound' | 'resume' | 'result'
    spawnToolId?: string
    type?: string
    title?: string
    status?: string
    result?: string
    usage?: { tokens?: number; toolUses?: number; durationMs?: number }
  }
  plan: { op: 'replace' | 'upsert'; items: PlanItem[] }
  shell: {
    phase: 'start' | 'note' | 'stopping' | 'end'
    shellId: string
    kind?: 'shell' | 'monitor'
    command?: string
    label?: string
    cwd?: string
    ref?: string
    persistent?: boolean
    timeoutMs?: number
    status?: 'finished' | 'failed' | 'stopped'
    exitCode?: number
    tail?: string
    summary?: string
  }
  move: MoveBody
  prompt_queued: { requestId: string; text: string; retryOf?: string; first?: boolean }
  queue: { phase: 'held' | 'released'; requestId?: string; reason?: string; detail?: string }
}
