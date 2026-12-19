import { useCallback, useEffect, useRef, useState } from 'react'
import {
  getDefaultPermissionLevel,
  PERMISSION_LEVEL_OPTIONS,
<<<<<<< HEAD:app/panes/src/features/agent/composer/use-permission-level.ts
} from '@/features/agent/api/provider/agent-providers-api'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { setChatPermissionLevel } from '@/features/agent/api/chat/agent-chat-commands'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import { toast } from '@/features/window/stores/notice/toast-store'
import { toastHostFailure } from '@/features/hosts/lib/failure/host-failure-notice'
import { useChatHost } from '@/lib/host/host-resolve'
=======
} from '@/features/agent/api/provider/agent-providers-api'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { setChatPermissionLevel } from '@/features/agent/api/chat/agent-chat-commands'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import { toast } from '@/features/window/stores/notice/toast-store'
import { toastHostFailure } from '@/features/hosts/lib/failure/host-failure-notice'
import { useChatHost } from '@/lib/host/host-resolve'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/permission/use-permission-level.ts

interface KnownLevel {
  hostId: string
  level: PermissionLevel
}

function watchDefaultLevel(hostId: string, onKnown: (known: KnownLevel | null) => void) {
  let live = true
  getDefaultPermissionLevel(hostId).then(
    (level) => live && onKnown({ hostId, level }),
    () => live && onKnown(null),
  )
  return () => {
    live = false
  }
}

function useInheritedLevel(scope: {
  hostId: string | null
  inherits: boolean
}): PermissionLevel | null {
  const { hostId, inherits } = scope
  const [known, setKnown] = useState<KnownLevel | null>(null)
  useEffect(() => {
    if (!inherits || hostId === null) return
    return watchDefaultLevel(hostId, setKnown)
  }, [hostId, inherits])
  return known?.hostId === hostId ? known.level : null
}

function offeredLevel(wanted: PermissionLevel, offered: PermissionLevel[]): PermissionLevel {
  const order = PERMISSION_LEVEL_OPTIONS.map((opt) => opt.value)
  const offers = new Set(offered)
  return order.slice(order.indexOf(wanted)).find((l) => offers.has(l)) ?? offered.at(-1) ?? wanted
}

function reportWriteFailure(err: unknown) {
  if (toastHostFailure(err)) return
  toast.error('Could not set permission level', 'Crowbar could not reach the daemon — try again.')
}

interface PickScope {
  wsId: string
  chatId: string
  draft: PermissionTarget['draft']
}

function usePickedLevel({ wsId, chatId, draft }: PickScope) {
  const [picked, setPicked] = useState<PermissionLevel | null>(null)
  const writeGeneration = useRef(0)
  const settleFailure = useCallback((err: unknown, generation: number) => {
    if (writeGeneration.current !== generation) return
    setPicked(null)
    reportWriteFailure(err)
  }, [])
  const setLevel = useCallback(
    (value: PermissionLevel | '' | null) => {
      if (!value) return
      if (draft) return draft.onPick(value)
      const generation = ++writeGeneration.current
      setPicked(value)
      setChatPermissionLevel(wsId, chatId, value).catch((err: unknown) =>
        settleFailure(err, generation),
      )
    },
    [wsId, chatId, draft, settleFailure],
  )
  return { picked, setLevel }
}

interface LevelScope {
  picked: PermissionLevel | null
  pinned: PermissionLevel | ''
  inherited: PermissionLevel | null
  offered: PermissionLevel[]
}

function resolveLevel({ picked, pinned, inherited, offered }: LevelScope): PermissionLevel | '' {
  if (picked) return picked
  if (pinned) return pinned
  return inherited && offered.length > 0 ? offeredLevel(inherited, offered) : ''
}

export function usePermissionLevel(target: PermissionTarget | null) {
  const wsId = target?.wsId ?? ''
  const chatId = target?.chatId ?? ''
  const chatPinned = useChatField<PermissionLevel | ''>(chatId, (c) => c?.permissionLevel ?? '')
  const chatHost = useChatHost(chatId)
  const draft = target?.draft
  const pinned = draft ? draft.level : chatPinned
  const { picked, setLevel } = usePickedLevel({ wsId, chatId, draft })
  const inherits = target !== null && !picked && !pinned
  const inherited = useInheritedLevel({ hostId: draft?.hostId ?? chatHost, inherits })
  const options = PERMISSION_LEVEL_OPTIONS.filter((opt) => target?.levels?.includes(opt.value))
  const offered = options.map((opt) => opt.value)
  const level = resolveLevel({ picked, pinned, inherited, offered })
  return { options, level, setLevel }
}
