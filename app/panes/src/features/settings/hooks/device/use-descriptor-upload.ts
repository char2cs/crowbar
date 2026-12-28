import { useState } from 'react'
import type { Dispatch, SetStateAction } from 'react'
import { uploadDescriptor } from '@/features/agent/api/provider/agent-providers-api'
import { refreshProviders } from '@/features/settings/hooks/device/refresh-providers'
import { beginProviderWrite } from '@/features/settings/stores/agent-providers-store'
import { toast } from '@/features/window/stores/notice/toast-store'
import { report } from '@/lib/errors/report'

async function addDescriptor(file: File, onAdded: () => void) {
  const added = await uploadDescriptor(file)
  const seq = beginProviderWrite()
  onAdded()
  toast.success('Agent added', `${added.id} is now available as a provider.`)
  await refreshProviders(seq, 'Reopen this tab to load the new provider.')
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

  const recheckDescriptors = () => setDescriptorRefresh((n) => n + 1)
  const upload = (file: File) => uploadAndRefresh(file, setUploading, recheckDescriptors)

  return { uploading, descriptorRefresh, upload, recheckDescriptors }
}
