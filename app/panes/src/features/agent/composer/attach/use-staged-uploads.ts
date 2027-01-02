import {
  useCallback,
  useRef,
  useState,
  type Dispatch,
  type RefObject,
  type SetStateAction,
} from 'react'
import { nanoid } from 'nanoid'
import type { UploadChatAttachmentInput } from '@/features/agent/api/upload/upload-chat-attachment-input'
import { uploadOrWait } from '@/features/agent/composer/attach/upload-or-wait'
import {
  dropDraftFiles,
  useDraftFiles,
  type DraftFile,
} from '@/features/agent/composer/draft/persist/draft-file'
import { LIMIT_MB } from '@/features/agent/composer/attach/staged/attach-staged'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import { fileNameOf } from '@/lib/shell/desktop-file-upload'
import { UNREACHED, userWords } from '@/lib/errors/report'

const BYTES_PER_KB = 1024
const BYTES_PER_MB = BYTES_PER_KB * BYTES_PER_KB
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
  handOver: (id: number) => void
}

interface UploadJob {
  scope: UploadScope
  input: UploadChatAttachmentInput
  id: number
  uploadId: string
}

function stagedItem(input: UploadChatAttachmentInput, id: number): Staged {
  const { name, size: bytes = null } =
    'file' in input ? input.file : { ...input, name: input.name ?? fileNameOf(input.path) }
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
  uploadOrWait(scope.wsId, scope.chatId, input, options).then(
    (markdown) => {
      if (markdown === null) return scope.handOver(id)
      scope.settle(id, { status: UPLOAD_STATUS.done, markdown })
    },
    (err: unknown) => settleFailure(job, controller, err),
  )
}

const mirrored = (index: number) => -(index + 1)

function waitingItem(file: DraftFile, index: number): Staged {
  const { name, size: bytes = null } = file
  return { id: mirrored(index), name, bytes, status: UPLOAD_STATUS.waiting }
}

function useWaitingFiles(chatId: string) {
  const held = useDraftFiles(chatId) ?? []
  const fileAt = (id: number): DraftFile | undefined => held[mirrored(id)]
  return { rows: held.map(waitingItem), fileAt }
}

interface StageScope extends Omit<UploadScope, 'uploads'> {
  uploads: RefObject<UploadScope['uploads']>
}

function useStage(scope: StageScope, setItems: Dispatch<SetStateAction<Staged[]>>) {
  const { wsId, chatId, uploads, settle, handOver } = scope
  const nextId = useRef(0)
  const stage = useCallback(
    (input: UploadChatAttachmentInput) => {
      const item = stagedItem(input, nextId.current++)
      setItems((current) => [...current, item])
      if (item.status === UPLOAD_STATUS.bad) return
      const scope = { wsId, chatId, uploads: uploads.current, settle, handOver }
      runUpload({ scope, input, id: item.id, uploadId: nanoid() })
    },
    [wsId, chatId, uploads, settle, handOver, setItems],
  )

  return stage
}

export function useStagedUploads(wsId: string, chatId: string) {
  const [staged, setItems] = useState<Staged[]>([])
  const waiting = useWaitingFiles(chatId)
  const uploads = useRef(new Map<number, AbortController>())

  const settle = useCallback((id: number, patch: Partial<Staged>) => {
    setItems((current) => current.map((item) => (item.id === id ? { ...item, ...patch } : item)))
  }, [])

  const handOver = useCallback((id: number) => {
    setItems((current) => current.filter((item) => item.id !== id))
  }, [])

  const stage = useStage({ wsId, chatId, uploads, settle, handOver }, setItems)

  const remove = useCallback(
    (id: number) => {
      const held = waiting.fileAt(id)
      if (held) return void dropDraftFiles(chatId, [held])
      uploads.current.get(id)?.abort()
      uploads.current.delete(id)
      handOver(id)
    },
    [chatId, waiting, handOver],
  )

  const abortAll = useCallback(() => {
    for (const controller of uploads.current.values()) controller.abort()
    uploads.current.clear()
  }, [])

  return { items: [...staged, ...waiting.rows], stage, remove, abortAll }
}
