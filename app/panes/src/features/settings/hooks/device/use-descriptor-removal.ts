import { useState } from 'react'
import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
import { removeDescriptor } from '@/features/agent/api/provider/agent-providers-api'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { refreshProviders } from '@/features/settings/hooks/device/refresh-providers'
import type { RemovalTarget } from '@/features/settings/types/removal-target'
import { beginProviderWrite } from '@/features/settings/stores/agent-providers-store'
import { report, userWords } from '@/lib/errors/report'

interface DescriptorRemovalOptions {
  onRemoved: () => void
  hostId?: string
  hostName?: string
}

interface Refusal {
  hostId: string
  message: string | null
}

async function requestRemoval(id: string, hostId: string): Promise<Refusal | null> {
  try {
    await removeDescriptor(id, hostId === LOCAL_HOST.id ? undefined : hostId)
    return null
  } catch (error) {
    report(error, { action: 'Could not remove agent' })
    return { hostId, message: userWords(error) ?? null }
  }
}

const confirmRemoval = (name: string, host: string) =>
  primitiveConfirm(
    `Its descriptor is deleted from ${host}. The CLI itself stays installed. Chats that used it stay readable, but can't continue.`,
    { title: `Remove ${name}?`, confirmLabel: 'Remove', destructive: true },
  )

export function useDescriptorRemoval({
  onRemoved,
  hostId = LOCAL_HOST.id,
  hostName = 'this computer',
}: DescriptorRemovalOptions) {
  const [refused, setRefused] = useState<Refusal | null>(null)

  const remove = async ({ id, name }: RemovalTarget) => {
    if (!(await confirmRemoval(name, hostName))) return
    setRefused(null)
    const refusal = await requestRemoval(id, hostId)
    if (refusal) return setRefused(refusal)
    const seq = beginProviderWrite()
    onRemoved()
    await refreshProviders(seq, 'Reopen this tab to update the list.', hostId)
  }

  return { remove, refusal: refused?.hostId === hostId ? refused.message : null }
}
