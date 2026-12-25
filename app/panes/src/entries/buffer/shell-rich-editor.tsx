import { useCallback, useEffect, useMemo, useRef, type RefObject } from 'react'
import { useStore } from 'zustand'
import { ErrorBoundary } from '@/components/error-boundary'
import { documentUri } from '@/features/editor/documents/document-ref'
import { useReadOnlyReason } from '@/features/editor/hooks/appearance/use-read-only-reason'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/asset/markdown-asset-info'
import { FallbackToSource } from '@/features/editor/markdown/view/fallback-to-source'
import { RichMarkdownEditor } from '@/features/editor/markdown/edit/rich-markdown-editor'
import { MarkdownViewButton } from '@/features/editor/markdown/view/markdown-view-button'
import { toast } from '@/features/window/stores/notice/toast-store'
import type { DocumentRef } from '@/lib/api/document/documents'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { APPLE_KEYBOARD } from '@/lib/shell/platform'
import { documentSession } from './document-session'

type Shell = Pick<PaneClient, 'editDocument' | 'showSource' | 'saveDocument'>

interface ShellRichEditorProps {
  client: Shell
  doc: DocumentRef
  wsId: string
}

function isSaveChord(event: KeyboardEvent): boolean {
  const mod = APPLE_KEYBOARD ? event.metaKey : event.ctrlKey
  return mod && !event.shiftKey && !event.altKey && event.key.toLowerCase() === 's'
}

const KEY_DOWN = 'keydown'
const READ_ONLY_KEY = 'read-only'
const EDIT_KEYS = ['Backspace', 'Delete', 'Enter']

function isEdit({ key, metaKey, ctrlKey }: KeyboardEvent): boolean {
  if (metaKey || ctrlKey) return false
  return (key.length === 1 && key !== ' ') || EDIT_KEYS.includes(key)
}

function onControl({ target }: Event): boolean {
  return target instanceof Element && target.closest('button, a, input, textarea') !== null
}

function onEdit(tell: () => void) {
  return (event: KeyboardEvent) => {
    if (isEdit(event) && !onControl(event)) tell()
  }
}

function listenForEdits(reason: string): () => void {
  const tell = () => toast.show({ message: reason, type: 'info', key: READ_ONLY_KEY })
  const onKeyDown = onEdit(tell)
  window.addEventListener(KEY_DOWN, onKeyDown)
  window.addEventListener('paste', tell)
  return () => {
    window.removeEventListener(KEY_DOWN, onKeyDown)
    window.removeEventListener('paste', tell)
  }
}

function useReadOnlyNotice(reason: string | null) {
  useEffect(() => (reason === null ? undefined : listenForEdits(reason)), [reason])
}

type Pending = RefObject<(() => void) | null>

function release(pending: Pending, flush: () => void) {
  if (pending.current === flush) pending.current = null
}

function saveOnChord(save: () => void) {
  return (event: KeyboardEvent) => {
    if (event.repeat || !isSaveChord(event)) return
    event.preventDefault()
    save()
  }
}

function usePendingEdit() {
  const pending: Pending = useRef<(() => void) | null>(null)
  const hold = useCallback((flush: () => void) => {
    pending.current = flush
    return () => release(pending, flush)
  }, [])
  const flush = useCallback(() => pending.current?.(), [])
  return { hold, flush }
}

function useSaveChord(save: () => void) {
  useEffect(() => {
    const onKeyDown = saveOnChord(save)
    window.addEventListener(KEY_DOWN, onKeyDown)
    return () => window.removeEventListener(KEY_DOWN, onKeyDown)
  }, [save])
}

function useHeldText() {
  const content = useStore(documentSession, (s) => s.text)
  const revision = useStore(documentSession, (s) => s.revision)
  return { content, revision }
}

function useWrite(client: Shell) {
  return useCallback((text: string, held: number) => client.editDocument(text, held), [client])
}

export function ShellRichEditor({ client, doc, wsId }: ShellRichEditorProps) {
  const held = useHeldText()
  const reason = useReadOnlyReason(wsId)
  useReadOnlyNotice(reason)
  const { hold, flush } = usePendingEdit()
  const write = useWrite(client)
  const asset = useMemo<MarkdownAssetInfo>(() => ({ doc }), [doc])
  const showSource = useCallback(() => {
    flush()
    client.showSource()
  }, [client, flush])
  const save = useCallback(() => {
    flush()
    client.saveDocument()
  }, [client, flush])
  const fallBack = useCallback(() => {
    client.showSource()
    toast.error('Rich markdown editor failed', 'Switched to source view for this file.')
  }, [client])
  useSaveChord(save)

  return (
    <div className="relative h-full">
      <div className="absolute right-2 top-2 z-[60] rounded-md bg-background/80 backdrop-blur-sm">
        <MarkdownViewButton view="rich" onClick={showSource} />
      </div>
      <ErrorBoundary fallback={<FallbackToSource onMount={fallBack} />}>
        <RichMarkdownEditor
          scrollKey={documentUri(doc)}
          {...held}
          write={write}
          holdPending={hold}
          asset={asset}
          linkWorkspace={doc.authority === 'host' ? null : wsId}
          readOnly={reason !== null}
        />
      </ErrorBoundary>
    </div>
  )
}
