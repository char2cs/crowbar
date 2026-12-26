import { useState } from 'react'
import type { Dispatch, SetStateAction } from 'react'
import {
  listGlobalProviders,
  uploadDescriptor,
} from '@/features/agent/api/provider/agent-providers-api'
import {
  beginProviderWrite,
  isLatestProviderWrite,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { toast } from '@/features/window/stores/notice/toast-store'
import { report } from '@/lib/errors/report'

async function refreshProviders(seq: number) {
  try {
    const resolved = await listGlobalProviders()
    if (isLatestProviderWrite(seq)) useAgentProvidersStore.getState().setProviders(resolved)
  } catch {
    if (isLatestProviderWrite(seq)) useAgentProvidersStore.getState().markUnavailable()
    toast.error('Could not refresh agents', 'Reopen this tab to load the new provider.')
  }
}

async function addDescriptor(file: File, onAdded: () => void) {
  const added = await uploadDescriptor(file)
  const seq = beginProviderWrite()
  onAdded()
  toast.success('Agent added', `${added.id} is now available as a provider.`)
  await refreshProviders(seq)
}

async function uploadAndRefresh(
  file: File,
  setUploading: Dispatch<SetStateAction<boolean>>,
  onAdded: () => void,
) {
  setUploading(true)
  try {
    await addDescriptor(file, onAdded)
  } catch (error) {
    report(error, { action: 'Could not add agent' })
  } finally {
    setUploading(false)
  }
}

export function useDescriptorUpload() {
  const [uploading, setUploading] = useState(false)
  const [descriptorRefresh, setDescriptorRefresh] = useState(0)

  const upload = (file: File) =>
    uploadAndRefresh(file, setUploading, () => setDescriptorRefresh((n) => n + 1))

  return { uploading, descriptorRefresh, upload }
}
