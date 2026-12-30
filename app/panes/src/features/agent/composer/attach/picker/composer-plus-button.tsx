import {
  Fragment,
  useMemo,
  useRef,
  useState,
  type ChangeEvent,
  type ComponentProps,
  type RefObject,
  type MouseEvent,
} from 'react'
import type { BaseUIEvent } from '@base-ui/react/types'
import { CameraIcon, ClipboardTextIcon, ImagesIcon, PaperclipIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown/dropdown-menu'
import { PlusIcon } from '@/features/agent/agent-icons'
import {
  ATTACH_SHORTCUT_LABEL,
  PASTE_SHORTCUT_LABEL,
  readClipboardImages,
} from '@/features/agent/composer/attach/picker/plus-menu'
import { ITEM_ICON_PX, messageItems } from '@/features/agent/composer/attach/picker/message-items'
import type { PlusItem } from '@/features/agent/composer/attach/picker/plus-item'
import { useShellDraws } from '@/lib/shell/sheet/shell-sheets'
import { report, UNREACHED } from '@/lib/errors/report'
import { toast } from '@/features/window/stores/notice/toast-store'
import { isCoarsePointer, useCoarsePointer } from '@/lib/interaction/coarse-pointer'
import { composerActionItems } from '@/features/agent/composer/slot/composer-action-items'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'

type MessageActions = Parameters<typeof messageItems>[0]

interface ComposerPlusButtonProps extends MessageActions {
  onOpenAttachFile: () => void
  onFiles: (files: File[]) => void
}

interface PhotoRefs {
  photos: RefObject<HTMLInputElement | null>
  camera: RefObject<HTMLInputElement | null>
}

const MENU_OFFSET_PX = 8
const MENU_LABEL = 'Add to this message'
const UNREADABLE_CLIPBOARD = 'Could not read the clipboard'

function deliverImages(files: File[], onFiles: (files: File[]) => void): void {
  if (files.length > 0) return onFiles(files)
  toast.info('No image on the clipboard')
}

function pasteImage(onFiles: (files: File[]) => void) {
  readClipboardImages().then(
    (files) => deliverImages(files, onFiles),
    (err: unknown) => report(err, { action: UNREADABLE_CLIPBOARD, fallback: UNREACHED }),
  )
}

function attachItem({ onOpenAttachFile }: ComposerPlusButtonProps): PlusItem {
  const touch = isCoarsePointer()
  return {
    id: 'attach',
    label: touch ? 'Attach files' : 'Attach files…',
    icon: <PaperclipIcon size={ITEM_ICON_PX} />,
    glyph: 'Paperclip',
    hint: touch ? undefined : ATTACH_SHORTCUT_LABEL,
    run: onOpenAttachFile,
  }
}

function touchItems(props: ComposerPlusButtonProps, refs: PhotoRefs): PlusItem[] {
  return [
    {
      id: 'photos',
      label: 'Photo library',
      icon: <ImagesIcon size={ITEM_ICON_PX} />,
      glyph: 'Images',
      run: () => refs.photos.current?.click(),
    },
    {
      id: 'camera',
      label: 'Take a photo',
      icon: <CameraIcon size={ITEM_ICON_PX} />,
      glyph: 'Camera',
      run: () => refs.camera.current?.click(),
    },
    attachItem(props),
  ]
}

function desktopItems(props: ComposerPlusButtonProps): PlusItem[] {
  return [
    attachItem(props),
    {
      id: 'paste',
      label: 'Paste image',
      icon: <ClipboardTextIcon size={ITEM_ICON_PX} />,
      glyph: 'ClipboardText',
      hint: PASTE_SHORTCUT_LABEL,
      run: () => pasteImage(props.onFiles),
    },
  ]
}

function plusItems(
  props: ComposerPlusButtonProps,
  refs: PhotoRefs,
  actions: PlusItem[],
): PlusItem[] {
  return [
    ...(isCoarsePointer() ? touchItems(props, refs) : desktopItems(props)),
    ...messageItems(props, actions),
  ]
}

function PhotoInputs({ refs, onFiles }: { refs: PhotoRefs; onFiles: (files: File[]) => void }) {
  const picked = (event: ChangeEvent<HTMLInputElement>) => {
    onFiles(Array.from(event.target.files ?? []))
    event.target.value = ''
  }
  return (
    <>
      <input
        ref={refs.photos}
        type="file"
        accept="image/*"
        multiple
        hidden
        aria-label="Photo library"
        onChange={picked}
      />
      <input
        ref={refs.camera}
        type="file"
        accept="image/*"
        capture="environment"
        hidden
        aria-label="Camera"
        onChange={picked}
      />
    </>
  )
}

interface PlusMenuItemProps {
  item: PlusItem
  onPick: (item: PlusItem, event: BaseUIEvent<MouseEvent>) => void
}

function PlusMenuItem({ item, onPick }: PlusMenuItemProps) {
  return (
    <Fragment>
      {item.divider && <DropdownMenuSeparator className="plus-rule" />}
      <DropdownMenuItem
        className="plus-item"
        disabled={item.disabled}
        onClick={(event) => onPick(item, event)}
      >
        {item.icon}
        <span className="plus-label">{item.label}</span>
        {item.hint && <span className="plus-hint">{item.hint}</span>}
      </DropdownMenuItem>
    </Fragment>
  )
}

const TRIGGER = {
  className: 'plusbtn rounded-full',
  'aria-label': MENU_LABEL,
  title: MENU_LABEL,
}

function keepKeyboard(
  event: BaseUIEvent<MouseEvent>,
  took: RefObject<boolean>,
  close: () => void,
): void {
  took.current = true
  event.preventBaseUIHandler()
  close()
}

function MenuPlus({ items }: { items: PlusItem[] }) {
  const [open, setOpen] = useState(false)
  const took = useRef(false)
  const onOpenChange: ComponentProps<typeof DropdownMenu>['onOpenChange'] = (next) => {
    took.current &&= !next
    setOpen(next)
  }
  const onPick = (item: PlusItem, event: BaseUIEvent<MouseEvent>) => {
    if (item.takesKeyboard) keepKeyboard(event, took, () => setOpen(false))
    item.run()
  }
  return (
    <DropdownMenu open={open} onOpenChange={onOpenChange}>
      <DropdownMenuTrigger
        render={<Button variant="ghost" size="icon-xs" />}
        {...TRIGGER}
        data-open={open || undefined}
      >
        <PlusIcon size={ITEM_ICON_PX} />
      </DropdownMenuTrigger>
      <DropdownMenuContent
        align="end"
        side="top"
        sideOffset={MENU_OFFSET_PX}
        className="plus-menu"
        finalFocus={() => !took.current}
      >
        {items.map((item) => (
          <PlusMenuItem key={item.id} item={item} onPick={onPick} />
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function PagePlus(props: ComposerPlusButtonProps) {
  const touch = useCoarsePointer()
  const photos = useRef<HTMLInputElement>(null)
  const camera = useRef<HTMLInputElement>(null)
  const refs = useMemo<PhotoRefs>(() => ({ photos, camera }), [])
  const run = useSlotFeed((state) => state.run)
  const declared = useSlotFeed((state) => state.actions)
  const items = plusItems(props, refs, composerActionItems(declared, run))
  return (
    <>
      <MenuPlus items={items} />
      {touch && <PhotoInputs refs={refs} onFiles={props.onFiles} />}
    </>
  )
}

function ShellPlus({ onOpen }: { onOpen: () => void }) {
  return (
    <Button variant="ghost" size="icon-xs" {...TRIGGER} onClick={onOpen}>
      <PlusIcon size={ITEM_ICON_PX} />
    </Button>
  )
}

export function ComposerPlusButton(props: ComposerPlusButtonProps) {
  const isShellDrawn = useShellDraws('add')
  return isShellDrawn ? <ShellPlus onOpen={props.onOpenAttachFile} /> : <PagePlus {...props} />
}
