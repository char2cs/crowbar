import { useCallback, useRef, useState } from 'react'
import { nanoid } from 'nanoid'
<<<<<<< HEAD:app/panes/src/features/agent/composer/lib/use-staged-uploads.ts
import type { UploadChatAttachmentInput } from '@/features/agent/api/upload/upload-chat-attachment-input'
import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/upload/attachment-upload'
import { LIMIT_MB } from '@/features/agent/composer/attach/staged/attach-staged'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import { fileNameOf } from '@/lib/bridge/desktop-file-upload'
=======
import type { UploadChatAttachmentInput } from '@/features/agent/api/upload/upload-chat-attachment-input'
import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/upload/attachment-upload'
import { LIMIT_MB } from '@/features/agent/composer/attach/staged/attach-staged'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import { fileNameOf } from '@/lib/bridge/desktop-file-upload'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/attach/upload/use-staged-uploads.ts
import { UNREACHED, userWords } from '@/lib/errors/report'

const BYTES_PER_MB = 1024 * 1024
const RESTARTED: Partial<Staged> = {
  status: UPLOAD_STATUS.uploading,
  loaded: undefined,
  problem: undefined,
  retry: undefined,
}

interface UploadScope {
  wsId: string
  chatId: string
  uploads: Map<number, AbortController>
  settle: (id: number, patch: Partial<Staged>) => void
}

interface UploadJob {
  scope: UploadScope
  input: UploadChatAttachmentInput
  id: number
  uploadId: string
}

function stagedItem(input: UploadChatAttachmentInput, id: number): Staged {
  const name = 'file' in input ? input.file.name : fileNameOf(input.path)
  const bytes = 'file' in input ? input.file.size : null
  if (bytes !== null && bytes > LIMIT_MB * BYTES_PER_MB) {
    const problem = `too large, the limit is ${LIMIT_MB} MB`
    return { id, name, bytes, status: UPLOAD_STATUS.bad, problem }
  }
  return { id, name, bytes, status: UPLOAD_STATUS.uploading }
}

function settleFailure(job: UploadJob, controller: AbortController, err: unknown) {
  if (controller.signal.aborted) return
  job.scope.settle(job.id, {
    status: UPLOAD_STATUS.bad,
    problem: userWords(err, UNREACHED) ?? UNREACHED,
    retry: () => runUpload(job),
  })
}

function runUpload(job: UploadJob) {
  const { scope, input, id, uploadId } = job
  const controller = new AbortController()
  scope.uploads.set(id, controller)
  scope.settle(id, RESTARTED)
  const options = {
    id: uploadId,
    signal: controller.signal,
    onProgress: (loaded: number) => scope.settle(id, { loaded }),
  }
  uploadAttachmentMarkdown(scope.wsId, scope.chatId, input, options).then(
    (markdown) => scope.settle(id, { status: UPLOAD_STATUS.done, markdown }),
    (err: unknown) => settleFailure(job, controller, err),
  )
}

export function useStagedUploads(wsId: string, chatId: string) {
  const [items, setItems] = useState<Staged[]>([])
  const nextId = useRef(0)
  const uploads = useRef(new Map<number, AbortController>())

  const settle = useCallback((id: number, patch: Partial<Staged>) => {
    setItems((current) => current.map((item) => (item.id === id ? { ...item, ...patch } : item)))
  }, [])

  const stage = useCallback(
    (input: UploadChatAttachmentInput) => {
      const item = stagedItem(input, nextId.current++)
      setItems((current) => [...current, item])
      if (item.status === UPLOAD_STATUS.bad) return
      const scope = { wsId, chatId, uploads: uploads.current, settle }
      runUpload({ scope, input, id: item.id, uploadId: nanoid() })
    },
    [wsId, chatId, settle],
  )

  const remove = useCallback((id: number) => {
    uploads.current.get(id)?.abort()
    uploads.current.delete(id)
    setItems((current) => current.filter((item) => item.id !== id))
  }, [])

  const abortAll = useCallback(() => {
    for (const controller of uploads.current.values()) controller.abort()
    uploads.current.clear()
  }, [])

  return { items, stage, remove, abortAll }
}
