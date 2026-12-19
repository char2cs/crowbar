import type { ChangeEvent, ComponentProps, DragEvent, KeyboardEvent, RefObject } from 'react'
import { useCallback, useRef, useState } from 'react'
import { XIcon } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/attach-file-modal.tsx
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogContent } from '@/components/ui/dialog/dialog-content'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'
import { AttachFileList } from '@/features/agent/composer/attach/picker/attach-file-list'
import { useStagedUploads } from '@/features/agent/composer/attach/upload/use-staged-uploads'
=======
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogContent } from '@/components/ui/dialog/dialog-content'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'
import { AttachFileList } from '@/features/agent/composer/attach/picker/attach-file-list'
import { useStagedUploads } from '@/features/agent/composer/attach/upload/use-staged-uploads'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/attach/picker/attach-file-modal.tsx
import { useTauriFileDrop } from '@/features/file-system/lib/tauri-file-drop'
import { NativeAttachSheetView } from '@/features/agent/composer/attach/picker/native-attach-sheet-view'
import { useOnCancel } from '@/features/agent/composer/field/use-on-cancel'
import { attachSheetFiles, LIMIT_MB, summarize } from '@/features/agent/composer/attach/staged/attach-staged'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import { hasNativeChrome } from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import { IS_MOBILE } from '@/lib/bridge/platform'

const CLOSE_ICON_SIZE = 13
const FILES_TYPE = 'Files'
const IMAGE_ACCEPT = 'image/*'
const SOURCES = [
  { id: 'photos', title: 'Photos', icon: 'Images' },
  { id: 'camera', title: 'Camera', icon: 'Camera' },
  { id: 'files', title: 'Files', icon: 'Folder' },
] as const

type InputRef = RefObject<HTMLInputElement | null>
type Staging = ReturnType<typeof useStagedUploads>
type Controller = ReturnType<typeof useAttachController>

interface AttachFileModalProps {
  wsId: string
  chatId: string
  open: boolean
  onClose: () => void
  onInsertMarkdown: (markdown: string) => void
}

const carriesFiles = (event: DragEvent) => event.dataTransfer.types.includes(FILES_TYPE)

function useDropZone(stage: Staging['stage']) {
  const [dropTarget, setDropTarget] = useState(false)
  const dropzoneRef = useRef<HTMLDivElement>(null)
  const onTauriDrop = useCallback(
    (paths: string[]) => {
      setDropTarget(false)
      for (const path of paths) stage({ path })
    },
    [stage],
  )
  useTauriFileDrop(dropzoneRef, onTauriDrop)
  const onDragOver = useCallback((event: DragEvent) => {
    if (!carriesFiles(event)) return
    event.preventDefault()
    setDropTarget(true)
  }, [])
  const onDragLeave = useCallback(() => setDropTarget(false), [])
  const onDrop = useCallback(
    (event: DragEvent) => {
      setDropTarget(false)
      if (!carriesFiles(event)) return
      event.preventDefault()
      for (const file of Array.from(event.dataTransfer.files)) stage({ file })
    },
    [stage],
  )
  return { dropzoneRef, dropTarget, onDragOver, onDragLeave, onDrop }
}

function useSourcePicker() {
  const [picking, setPicking] = useState(false)
  const photos = useRef<HTMLInputElement>(null)
  const camera = useRef<HTMLInputElement>(null)
  const files = useRef<HTMLInputElement>(null)
  const back = useCallback(() => setPicking(false), [])
  const onCancel = picking ? back : null
  useOnCancel(photos, onCancel)
  useOnCancel(camera, onCancel)
  useOnCancel(files, onCancel)
  const refs = { photos, camera, files }
  const sources = SOURCES.map((source) => ({ ...source, input: refs[source.id] }))
  return { picking, setPicking, refs, sources }
}

function insertableMarkdown(items: Staged[]): string[] {
  return items.flatMap((item) =>
    item.status === UPLOAD_STATUS.done && item.markdown ? [item.markdown] : [],
  )
}

function useAttachController(props: AttachFileModalProps) {
  const { wsId, chatId, onClose, onInsertMarkdown } = props
  const staging = useStagedUploads(wsId, chatId)
  const zone = useDropZone(staging.stage)
  const picker = useSourcePicker()
  const summary = summarize(staging.items)
  const attach = () => {
    if (!summary.ready) return
    for (const markdown of insertableMarkdown(staging.items)) onInsertMarkdown(markdown)
    onClose()
  }
  const cancel = () => {
    staging.abortAll()
    onClose()
  }
  const browse = (event: ChangeEvent<HTMLInputElement>) => {
    picker.setPicking(false)
    for (const file of Array.from(event.target.files ?? [])) staging.stage({ file })
    event.target.value = ''
  }
  return { staging, zone, picker, summary, attach, cancel, browse }
}

function AttachButton(props: ComponentProps<'button'>) {
  return <button type="button" className="attach-btn" {...props} />
}

function SourceInput({ label, inputRef, ctl, ...rest }: SourceInputProps) {
  return (
    <input ref={inputRef} type="file" hidden aria-label={label} onChange={ctl.browse} {...rest} />
  )
}

interface SourceInputProps extends Omit<ComponentProps<'input'>, 'ref'> {
  label: string
  inputRef: InputRef
  ctl: Controller
}

function PhotosInput({ ctl }: { ctl: Controller }) {
  return (
    <SourceInput
      label="Photos"
      inputRef={ctl.picker.refs.photos}
      ctl={ctl}
      accept={IMAGE_ACCEPT}
      multiple
    />
  )
}

function CameraInput({ ctl }: { ctl: Controller }) {
  return (
    <SourceInput
      label="Camera"
      inputRef={ctl.picker.refs.camera}
      ctl={ctl}
      accept={IMAGE_ACCEPT}
      capture="environment"
    />
  )
}

function FilesInput({ ctl }: { ctl: Controller }) {
  return <SourceInput label="Choose files" inputRef={ctl.picker.refs.files} ctl={ctl} multiple />
}

interface NativeActions {
  pickSource: (id: string) => void
  removeFile: (id: number) => void
  retryFile: (id: string) => void
  attach: () => void
  cancel: () => void
}

function runNativeIntent(intent: NativeChromeIntent, run: NativeActions) {
  if (intent.type === 'pickAttachSource') return run.pickSource(intent.id)
  if (intent.type === 'removeAttachFile') return run.removeFile(Number(intent.id))
  if (intent.type === 'retryAttachFile') return run.retryFile(intent.id)
  if (intent.type === 'attachFiles') return run.attach()
  if (intent.type === 'closeAttachSheet') return run.cancel()
}

function nativeActions(ctl: Controller): NativeActions {
  const { staging, picker } = ctl
  const pickSource = (id: string) => {
    picker.setPicking(true)
    picker.sources.find((source) => source.id === id)?.input.current?.click()
  }
  return {
    pickSource,
    removeFile: staging.remove,
    retryFile: (id) => staging.items.find((item) => String(item.id) === id)?.retry?.(),
    attach: ctl.attach,
    cancel: ctl.cancel,
  }
}

function NativeAttach({ open, ctl }: { open: boolean; ctl: Controller }) {
  const { summary, staging, picker } = ctl
  const sheet = {
    title: 'Attach files',
    note: `Images, PDFs, text and code, up to ${LIMIT_MB} MB each.`,
    sources: SOURCES.map(({ id, title, icon }) => ({ id, title, icon })),
    files: attachSheetFiles(staging.items),
    hint: summary.hint,
    attachLabel: summary.attachLabel,
    canAttach: summary.ready,
  }
  return (
    <>
      <NativeAttachSheetView
        open={open && !picker.picking}
        sheet={sheet}
        onIntent={(intent) => runNativeIntent(intent, nativeActions(ctl))}
      />
      <PhotosInput ctl={ctl} />
      <CameraInput ctl={ctl} />
      <FilesInput ctl={ctl} />
    </>
  )
}

function MobileSources({ ctl }: { ctl: Controller }) {
  return (
    <>
      <div className="attach-sources">
        {ctl.picker.sources.map((source) => (
          <AttachButton key={source.id} onClick={() => source.input.current?.click()}>
            {source.title}
          </AttachButton>
        ))}
      </div>
      <div className="attach-help">Images, PDFs, text and code, up to {LIMIT_MB} MB each.</div>
      <PhotosInput ctl={ctl} />
      <CameraInput ctl={ctl} />
    </>
  )
}

function DesktopDrop({ ctl, onClose }: { ctl: Controller; onClose: () => void }) {
  const { zone, picker } = ctl
  return (
    <>
      <AttachButton className="attach-close" aria-label="Close" onClick={onClose}>
        <XIcon size={CLOSE_ICON_SIZE} />
      </AttachButton>
      <div
        ref={zone.dropzoneRef}
        data-testid="attach-file-dropzone"
        className="attach-drop"
        data-drop-target={zone.dropTarget || undefined}
        onDragOver={zone.onDragOver}
        onDragLeave={zone.onDragLeave}
        onDrop={zone.onDrop}
      >
        <span className="attach-drop-big">
          Drop files here or{' '}
          <AttachButton className="attach-link" onClick={() => picker.refs.files.current?.click()}>
            choose from your computer
          </AttachButton>
        </span>
        <span className="attach-drop-sm">
          Images, PDFs, text and code, up to {LIMIT_MB} MB each
        </span>
      </div>
    </>
  )
}

function AttachFooter({ ctl }: { ctl: Controller }) {
  const { staging, summary, attach, cancel } = ctl
  return (
    <>
      <AttachFileList items={staging.items} onRemove={staging.remove} />
      <div className="attach-foot">
        {summary.hint && <span className="attach-hint">{summary.hint}</span>}
        <span className="attach-grow" />
        <AttachButton onClick={cancel}>
          Cancel
          {!IS_MOBILE && <kbd>esc</kbd>}
        </AttachButton>
        <AttachButton
          data-primary={summary.ready || undefined}
          disabled={!summary.ready}
          onClick={attach}
        >
          {summary.attachLabel}
          {!IS_MOBILE && <kbd>↵</kbd>}
        </AttachButton>
      </div>
    </>
  )
}

function AttachDialog({
  open,
  onClose,
  ctl,
}: Pick<AttachFileModalProps, 'open' | 'onClose'> & { ctl: Controller }) {
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key !== 'Enter' || event.target instanceof HTMLButtonElement) return
    event.preventDefault()
    ctl.attach()
  }
  return (
    <Dialog open={open} onOpenChange={(next) => !next && ctl.cancel()}>
      <DialogContent
        className={IS_MOBILE ? 'attach-sheet' : 'attach-dlg'}
        showCloseButton={false}
        onKeyDown={onKeyDown}
      >
        {IS_MOBILE && <span className="plus-grab" aria-hidden="true" />}
        <DialogTitle className="attach-title">Attach files</DialogTitle>
        {IS_MOBILE ? <MobileSources ctl={ctl} /> : <DesktopDrop ctl={ctl} onClose={onClose} />}
        <FilesInput ctl={ctl} />
        <AttachFooter ctl={ctl} />
      </DialogContent>
    </Dialog>
  )
}

export function AttachFileModal(props: AttachFileModalProps) {
  const ctl = useAttachController(props)
  if (hasNativeChrome()) return <NativeAttach open={props.open} ctl={ctl} />
  return <AttachDialog open={props.open} onClose={props.onClose} ctl={ctl} />
}
