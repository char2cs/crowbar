import { JSON_HEADERS } from '@/features/agent/api/json-headers'
import { apiFetch } from '@/lib/api/fetch'
<<<<<<< HEAD:app/panes/src/features/agent/api/agent-chat-commands.ts
import { chatBase, mapChat, mapShift } from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { AgentChatFolder } from '@/features/agent/api/folder/agent-chat-folder'
import type { FolderShift } from '@/features/agent/api/folder/folder-shift'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { chatBaseOn } from '@/lib/workspace/scope/workspace-scope-url'
import type { AgentPromptResult } from '@/features/agent/api/prompt/agent-prompt-result'
import type { SubmitAgentPromptOptions } from '@/features/agent/api/prompt/submit-agent-prompt-options'
import type { RetractAnswer } from '@/features/agent/api/choice/retract-answer'
=======
import { chatBase, mapChat, mapShift } from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { AgentChatFolder } from '@/features/agent/api/folder/agent-chat-folder'
import type { FolderShift } from '@/features/agent/api/folder/folder-shift'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { chatBaseOn } from '@/lib/workspace/scope/workspace-scope-url'
import type { AgentPromptResult } from '@/features/agent/api/prompt/agent-prompt-result'
import type { SubmitAgentPromptOptions } from '@/features/agent/api/prompt/submit-agent-prompt-options'
import type { RetractAnswer } from '@/features/agent/api/choice/retract-answer'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/api/chat/agent-chat-commands.ts

const POST = 'POST'

export async function answerChoice(
  wsId: string,
  chatId: string,
  choiceId: string,
  answer: { optionIds: string[]; content?: unknown },
): Promise<void> {
  const body = JSON.stringify({ optionIds: answer.optionIds, content: answer.content })
  await apiFetch<unknown>(
    `${chatBase(wsId)}/${encodeURIComponent(chatId)}` +
      `/choices/${encodeURIComponent(choiceId)}/answer`,
    { method: POST, headers: JSON_HEADERS, body },
  )
}

export async function submitAgentPrompt(
  options: SubmitAgentPromptOptions,
): Promise<AgentPromptResult> {
  const { wsId, id, text, clientRequestId, provider, model, effort, retryOf } = options
  return apiFetch<AgentPromptResult>(`${chatBase(wsId)}/${encodeURIComponent(id)}/prompts`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ text, clientRequestId, provider, model, effort, retryOf }),
  })
}

export async function retractPrompt(
  wsId: string,
  chatId: string,
  requestId: string,
): Promise<RetractAnswer> {
  return apiFetch<RetractAnswer>(
    `${chatBase(wsId)}/${encodeURIComponent(chatId)}/prompts/${encodeURIComponent(requestId)}/retract`,
    { method: POST },
  )
}

export async function setChatPermissionLevel(
  wsId: string,
  chatId: string,
  level: PermissionLevel,
): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(chatId)}/permission-level`, {
    method: 'PUT',
    headers: JSON_HEADERS,
    body: JSON.stringify({ level }),
  })
}

export async function switchProvider(
  wsId: string,
  id: string,
  provider: string,
  surface?: LandingChatPresentation,
): Promise<string> {
  const res = await apiFetch<{ id: string }>(`${chatBase(wsId)}/${encodeURIComponent(id)}/switch`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ provider, ...(surface && { surface }) }),
  })
  return res.id
}

export async function resumeChat(wsId: string, id: string): Promise<string> {
  const res = await apiFetch<{ id: string }>(`${chatBase(wsId)}/${encodeURIComponent(id)}/resume`, {
    method: POST,
  })
  return res.id
}

export async function compactChat(wsId: string, id: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/compact`, {
    method: POST,
  })
}

export async function stopShell(wsId: string, id: string, shellId: string): Promise<void> {
  await apiFetch<unknown>(
    `${chatBase(wsId)}/${encodeURIComponent(id)}/shells/${encodeURIComponent(shellId)}/stop`,
    { method: POST },
  )
}

export async function answerTerminalWait(
  wsId: string,
  chatId: string,
  answerId: string,
): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(chatId)}/terminal-wait/answer`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ answerId }),
  })
}

export async function stopChat(wsId: string, id: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/stop`, {
    method: POST,
  })
}

export async function killChat(hostId: string, chatId: string): Promise<void> {
  await apiFetch<unknown>(`${chatBaseOn(hostId, chatId)}/kill`, { method: POST })
}

export async function switchToTerminal(wsId: string, id: string): Promise<string> {
  const res = await apiFetch<{ id: string }>(
    `${chatBase(wsId)}/${encodeURIComponent(id)}/switch-to-terminal`,
    { method: POST },
  )
  return res.id
}

export async function switchToNative(wsId: string, id: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/switch-to-native`, {
    method: POST,
  })
}

export async function renameChat(wsId: string, id: string, title: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/rename`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ title }),
  })
}

export async function setChatPlacement(
  wsId: string,
  chatId: string,
  patch: { parentId?: string; order?: number; workspaceId?: string; label?: string },
): Promise<{ chat: AgentChat; shifted: AgentChatFolder[] }> {
  const raw = await apiFetch<{ chat: AgentChat } & Partial<FolderShift>>(
    `${chatBase(wsId)}/${encodeURIComponent(chatId)}/placement`,
    {
      method: 'PATCH',
      headers: JSON_HEADERS,
      body: JSON.stringify(patch),
    },
  )
  return { chat: mapChat(raw.chat), shifted: mapShift(raw) }
}
