import type { ChangeEvent, ComponentProps, DragEvent, KeyboardEvent, RefObject } from 'react'
import { useCallback, useRef, useState } from 'react'
import { XIcon } from '@phosphor-icons/react'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogContent } from '@/components/ui/dialog/dialog-content'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'
import { AttachFileList } from '@/features/agent/composer/attach/picker/attach-file-list'
import { useStagedUploads } from '@/features/agent/composer/attach/use-staged-uploads'
import { useFileDrop } from '@/features/file-system/file-drop'
import { useOnCancel } from '@/features/agent/composer/field/use-on-cancel'
import { LIMIT_MB, summarize } from '@/features/agent/composer/attach/staged/attach-staged'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import { useCoarsePointer } from '@/lib/interaction/coarse-pointer'

const CLOSE_ICON_SIZE = 13
const FILES_TYPE = 'Files'
const IMAGE_ACCEPT = 'image/*'
const SOURCES = [
  { id: 'photos', title: 'Photos' },
  { id: 'camera', title: 'Camera' },
  { id: 'files', title: 'Files' },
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
  const onFileDrop = useCallback(
    (paths: string[]) => {
      setDropTarget(false)
      for (const path of paths) stage({ path })
    },
    [stage],
  )
  useFileDrop(dropzoneRef, onFileDrop)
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

function TouchSources({ ctl }: { ctl: Controller }) {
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
  const touch = useCoarsePointer()
  return (
    <>
      <AttachFileList items={staging.items} onRemove={staging.remove} />
      <div className="attach-foot">
        {summary.hint && <span className="attach-hint">{summary.hint}</span>}
        <span className="attach-grow" />
        <AttachButton onClick={cancel}>
          Cancel
          {!touch && <kbd>esc</kbd>}
        </AttachButton>
        <AttachButton
          data-primary={summary.ready || undefined}
          disabled={!summary.ready}
          onClick={attach}
        >
          {summary.attachLabel}
          {!touch && <kbd>↵</kbd>}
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
  const touch = useCoarsePointer()
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key !== 'Enter' || event.target instanceof HTMLButtonElement) return
    event.preventDefault()
    ctl.attach()
  }
  return (
    <Dialog open={open} onOpenChange={(next) => !next && ctl.cancel()}>
      <DialogContent
        className={touch ? 'attach-sheet' : 'attach-dlg'}
        showCloseButton={false}
        onKeyDown={onKeyDown}
      >
        {touch && <span className="plus-grab" aria-hidden="true" />}
        <DialogTitle className="attach-title">Attach files</DialogTitle>
        {touch ? <TouchSources ctl={ctl} /> : <DesktopDrop ctl={ctl} onClose={onClose} />}
        <FilesInput ctl={ctl} />
        <AttachFooter ctl={ctl} />
      </DialogContent>
    </Dialog>
  )
}

export function AttachFileModal(props: AttachFileModalProps) {
  const ctl = useAttachController(props)
  return <AttachDialog open={props.open} onClose={props.onClose} ctl={ctl} />
}
