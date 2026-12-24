import type { ClipboardEvent, KeyboardEvent } from 'react'
import { createPlatePlugin, type PlateEditor } from 'platejs/react'
import { CodeBlockPlugin } from '@platejs/code-block/react'
import { nanoid } from 'nanoid'
import { shouldWrapAsTextAttachment } from '@/features/agent/composer/attach/staged/paste-threshold'
import { exceedsInlineSizeCap } from '@/features/agent/composer/attach/staged/inline-attachment-cap'
import {
  imageMarkdown,
  textAttachmentMarkdown,
} from '@/features/agent/composer/attach/attachment-markdown'
import { readClipboardImages } from '@/features/agent/composer/attach/picker/plus-menu'
import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/attachment-upload'
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import {
  insertAttachmentMarkdownInto,
  insertPendingImageInto,
  settlePendingImageInto,
} from '@/features/agent/composer/plate/chat-attachment-insert'
import {
  holdDraftPicture,
  settleDraftPicture,
} from '@/features/agent/composer/draft/persist/draft-persistence'
import { report, UNREACHED } from '@/lib/errors/report'

const PASTED = { image: 'image', file: 'file', text: 'text' } as const

type PastedKind = (typeof PASTED)[keyof typeof PASTED]

type PasteFileSink = (editor: PlateEditor, files: File[], kind: PastedKind) => void

interface ChatTarget {
  wsId: string
  chatId: string
}

interface ShiftState {
  held: boolean
}

const ATTACHMENT_FENCE_LANG_PREFIXES = ['text-attachment:', 'attachment:']
const SHIFT = 'Shift'

function isRealCodeBlock(node: { type?: string; lang?: unknown }): boolean {
  if (node.type !== CodeBlockPlugin.key) return false
  const lang = typeof node.lang === 'string' ? node.lang : ''
  return !ATTACHMENT_FENCE_LANG_PREFIXES.some((prefix) => lang.startsWith(prefix))
}

async function uploadImageMarkdown(target: ChatTarget, file: File): Promise<string> {
  const input = { file }
  const result = await uploadChatAttachment({ wsId: target.wsId, chatId: target.chatId, input })
  return imageMarkdown(result.filename, result.ref)
}

function settleImage(
  editor: PlateEditor,
  chatId: string,
  objectUrl: string,
  markdown: string | null,
): void {
  settlePendingImageInto(editor, objectUrl, markdown)
  settleDraftPicture(chatId, objectUrl, markdown)
}

async function attachImage(editor: PlateEditor, target: ChatTarget, file: File): Promise<void> {
  const objectUrl = URL.createObjectURL(file)
  holdDraftPicture(objectUrl)
  insertPendingImageInto(editor, objectUrl, file.name)
  try {
    settleImage(editor, target.chatId, objectUrl, await uploadImageMarkdown(target, file))
  } catch (err) {
    settleImage(editor, target.chatId, objectUrl, null)
    throw err
  } finally {
    URL.revokeObjectURL(objectUrl)
  }
}

async function attachFile(editor: PlateEditor, target: ChatTarget, file: File): Promise<void> {
  const markdown = await uploadAttachmentMarkdown(target.wsId, target.chatId, { file })
  insertAttachmentMarkdownInto(editor, markdown)
}

export function chatUploadSink(wsId: string, chatId: string): PasteFileSink {
  const target = { wsId, chatId }
  return (editor, files, kind) => {
    const failed = (err: unknown) =>
      report(err, { action: `Could not attach that ${kind}`, fallback: UNREACHED })
    const attach = kind === PASTED.image ? attachImage : attachFile
    for (const file of files) void attach(editor, target, file).catch(failed)
  }
}

function pasteFiles(editor: PlateEditor, event: ClipboardEvent, sink: PasteFileSink): boolean {
  const clipboard = event.clipboardData
  const imageItem = Array.from(clipboard?.items ?? []).find((item) =>
    item.type.startsWith('image/'),
  )
  if (imageItem) {
    event.preventDefault()
    const file = imageItem.getAsFile()
    if (file) sink(editor, [file], PASTED.image)
    return true
  }
  const otherFiles = Array.from(clipboard?.files ?? [])
  if (otherFiles.length === 0) return false
  event.preventDefault()
  sink(editor, otherFiles, PASTED.file)
  return true
}

function carriesNothing(event: ClipboardEvent): boolean {
  const clipboard = event.clipboardData
  if (!clipboard) return false
  if (clipboard.getData('text/plain')) return false
  return clipboard.items.length === 0 && clipboard.files.length === 0
}

// WebKitGTK gives the paste event no data for a picture; only an async read sees it.
function pasteUnlistedImages(editor: PlateEditor, event: ClipboardEvent, sink: PasteFileSink) {
  if (!carriesNothing(event)) return false
  event.preventDefault()
  void readClipboardImages()
    .then((files) => {
      if (files.length > 0) sink(editor, files, PASTED.image)
    })
    .catch((err: unknown) =>
      report(err, { action: 'Could not paste from the clipboard', fallback: UNREACHED }),
    )
  return true
}

function pasteText(editor: PlateEditor, event: ClipboardEvent, sink: PasteFileSink): boolean {
  const text = event.clipboardData?.getData('text/plain') ?? ''
  if (!shouldWrapAsTextAttachment(text)) return false
  event.preventDefault()
  if (!exceedsInlineSizeCap(text)) {
    insertAttachmentMarkdownInto(editor, textAttachmentMarkdown(nanoid(), text))
    return true
  }
  sink(editor, [new File([text], 'pasted.txt', { type: 'text/plain' })], PASTED.text)
  return true
}

function pasteInto(editor: PlateEditor, event: ClipboardEvent, sink: PasteFileSink) {
  if (editor.api.above({ match: isRealCodeBlock })) return
  if (pasteFiles(editor, event, sink) || pasteText(editor, event, sink)) return true
  if (pasteUnlistedImages(editor, event, sink)) return true
}

function pressShift(shift: ShiftState, event: KeyboardEvent) {
  if (event.key === SHIFT) shift.held = true
}

function releaseShift(shift: ShiftState, event: KeyboardEvent) {
  if (event.key === SHIFT) shift.held = false
}

export function createChatPastePlugin(sink: PasteFileSink) {
  const shift: ShiftState = { held: false }
  const handlers = {
    onKeyDown: ({ event }: { event: KeyboardEvent }) => pressShift(shift, event),
    onKeyUp: ({ event }: { event: KeyboardEvent }) => releaseShift(shift, event),
    onPaste: ({ editor, event }: { editor: PlateEditor; event: ClipboardEvent }) =>
      shift.held ? undefined : pasteInto(editor, event, sink),
  }
  return createPlatePlugin({ key: 'agent-chat-paste', handlers })
}
