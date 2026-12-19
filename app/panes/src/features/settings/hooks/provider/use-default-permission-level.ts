import { useCallback, useEffect, useRef, useState } from 'react'
import type { MutableRefObject } from 'react'
import {
  getDefaultPermissionLevel,
  updateDefaultPermissionLevel,
<<<<<<< HEAD:app/panes/src/features/settings/hooks/provider/use-default-permission-level.ts
} from '@/features/agent/api/provider/agent-providers-api'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { toast } from '@/features/window/stores/notice/toast-store'
=======
} from '@/features/agent/api/provider/agent-providers-api'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { toast } from '@/features/window/stores/notice/toast-store'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/hooks/use-default-permission-level.ts

const DAEMON_UNREACHABLE = 'Crowbar could not reach the daemon — try again.'

function fetchLevel(hostId?: string): Promise<PermissionLevel> {
  return hostId === undefined ? getDefaultPermissionLevel() : getDefaultPermissionLevel(hostId)
}

function writeLevel(value: PermissionLevel, hostId?: string): Promise<unknown> {
  return hostId === undefined
    ? updateDefaultPermissionLevel(value)
    : updateDefaultPermissionLevel(value, hostId)
}

function loadLevel(hostId: string | undefined, onLevel: (level: PermissionLevel) => void) {
  let cancelled = false
  void fetchLevel(hostId)
    .then((resolved) => !cancelled && onLevel(resolved))
    .catch(() => !cancelled && toast.error('Could not load permission level', DAEMON_UNREACHABLE))
  return () => {
    cancelled = true
  }
}

function rollbackWrite(
  writeGeneration: MutableRefObject<number>,
  generation: number,
  restore: () => void,
) {
  if (writeGeneration.current !== generation) return
  restore()
  toast.error('Could not save permission level', DAEMON_UNREACHABLE)
}

export function useDefaultPermissionLevel(hostId?: string) {
  const [level, setLevel] = useState<PermissionLevel>('guarded')
  const writeGeneration = useRef(0)

  useEffect(() => loadLevel(hostId, setLevel), [hostId])

  const change = useCallback(
    (value: PermissionLevel | null) => {
      if (!value) return
      const previous = level
      const generation = ++writeGeneration.current
      setLevel(value)
      const restore = () => setLevel(previous)
      void writeLevel(value, hostId).catch(() =>
        rollbackWrite(writeGeneration, generation, restore),
      )
    },
    [level, hostId],
  )

  return { level, change }
}
