import { entityStore } from '@/core/entities/entity/entity-store'
import { entityKey } from '@/core/stream/scope/host-scope'
import { qualify } from '@/lib/host/host-path'
import { OwningChatNotRecordedError } from '@/lib/errors/owning-chat-not-recorded-error'
import { hostIdForWorkspace } from '@/lib/host/host-resolve'
import {
  getOwningChatId,
  getWorkspaceIdOwnedByChat,
  getWorkspaceScope,
} from '@/lib/workspace/scope/workspace-scope'

class ChatSpaceNotRecordedError extends Error {
  constructor(readonly chatId: string) {
    super(`no space recorded for chat ${chatId}`)
    this.name = 'ChatSpaceNotRecordedError'
  }
}

export function chatBaseOn(hostId: string, chatId: string): string {
  const space = spaceIdOfChat(hostId, chatId)
  return qualify(hostId, `${spacePath(space)}/threads/${encodeURIComponent(chatId)}`)
}

function spacePath(spaceId: string): string {
  return `/v1/spaces/${encodeURIComponent(spaceId)}`
}

function threadPath(chatId: string): string {
  return `/v1/threads/${encodeURIComponent(chatId)}`
}

function spaceIdOfChat(hostId: string, chatId: string): string {
  const { byKind } = entityStore.getState()
  const at = entityKey(hostId, chatId)
  const held = byKind.thread[at]?.data.spaceId ?? byKind.chat[at]?.data.spaceId
  if (held) return held
  const wsId = getWorkspaceIdOwnedByChat(chatId)
  const owned = wsId === null ? undefined : getWorkspaceScope(wsId)?.projectId
  if (!owned) throw new ChatSpaceNotRecordedError(chatId)
  return owned
}

function scopeOf(wsId: string): { projectId: string; repoId: string } {
  const scope = getWorkspaceScope(wsId)
  if (!scope) throw new Error(`no project/repo scope recorded for workspace ${wsId}`)
  return scope
}

function spaceBase(wsId: string): string {
  const hostId = hostIdForWorkspace(wsId)
  return qualify(hostId, spacePath(scopeOf(wsId).projectId))
}

export function threadsBaseForWorkspace(wsId: string): string {
  return `${spaceBase(wsId)}/threads`
}

function chatAddress(wsId: string): { hostId: string; chatId: string } {
  const hostId = hostIdForWorkspace(wsId)
  const chatId = getOwningChatId(wsId)
  if (!chatId) throw new OwningChatNotRecordedError(wsId)
  return { hostId, chatId }
}

function ownedChatBase(wsId: string, leaf: string): string {
  const { hostId, chatId } = chatAddress(wsId)
  return qualify(hostId, `${threadPath(chatId)}/${leaf}`)
}

export function chatTerminalsBaseForWorkspace(wsId: string, chatId: string): string {
  return qualify(hostIdForWorkspace(wsId), `${threadPath(chatId)}/terminals`)
}

export function terminalsBaseForWorkspace(wsId: string): string {
  if (isHomeWorkspace(wsId)) return `${spaceBase(wsId)}/terminals`
  return ownedChatBase(wsId, 'terminals')
}

export function lspBaseForWorkspace(wsId: string): string {
  return ownedChatBase(wsId, 'lsp')
}

export function filesBaseForWorkspace(wsId: string): string {
  if (isHomeWorkspace(wsId)) return `${spaceBase(wsId)}/files`
  return ownedChatBase(wsId, 'files')
}

export function isHomeWorkspace(wsId: string): boolean {
  return getWorkspaceScope(wsId)?.repoId === ''
}
