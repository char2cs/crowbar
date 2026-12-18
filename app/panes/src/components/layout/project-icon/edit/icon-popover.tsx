import { useRef, useState, type KeyboardEvent, type ReactNode, type RefObject } from 'react'
import {
  PencilSimpleIcon,
  SmileyIcon,
  StarIcon,
  TrashIcon,
  UploadSimpleIcon,
} from '@phosphor-icons/react'
import { Popover, PopoverContent } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'
import { Avatar } from '@/components/ui/avatar/avatar'
import { AvatarImage } from '@/components/ui/avatar/avatar-image'
import { AvatarFallback } from '@/components/ui/avatar/avatar-fallback'
import { Button } from '@/components/ui/button/button'
import { Input } from '@/components/ui/input/input'
import { RepoAvatarImg } from '../repo-avatar-img'
import { apiFetch } from '@/lib/api/fetch'
import { toast } from '@/features/window/stores/notice/toast-store'
import { putIconFile } from './icon-upload'
import { openNativeDialog as openDialog } from '@/lib/native/native-dialog'
import { isTauri } from '@/lib/native/tauri-runtime'
import { report } from '@/lib/errors/report'

const PUT = 'PUT'

const EMOJI_MAX_LENGTH = 4

const ICON_SET_FAILURE = 'Failed to set icon'

const ACTION_CLASS = 'flex-1 gap-1 text-muted-foreground hover:text-foreground'

const ACTION_ICON_CLASS = 'size-3'

type ActionVariant = 'ghost' | 'secondary'

const GHOST: ActionVariant = 'ghost'

type Mutate = (task: () => Promise<unknown>, onFailure: (err: unknown) => void) => Promise<void>

function reportFailure(action: string) {
  return (err: unknown) => report(err, { action })
}

function notifyGithubAvatarFailure() {
  toast.error(
    'Could not fetch the GitHub avatar',
    'Check that the repo has a GitHub origin remote and the gh CLI is installed and authenticated.',
  )
}

async function pickDesktopImage(): Promise<string | null> {
  const selected = await openDialog({
    multiple: false,
    filters: [{ name: 'Images', extensions: ['png', 'jpg', 'jpeg', 'webp'] }],
  })
  return typeof selected === 'string' ? selected : null
}

function putEmoji(base: string, emoji: string) {
  return apiFetch(`${base}/icon/emoji`, {
    method: PUT,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ emoji }),
  })
}

function putImage(base: string, file: File) {
  const form = new FormData()
  form.append('icon', file)
  return apiFetch(`${base}/icon`, { method: PUT, body: form })
}

function versionedUrl(iconUrl: string | undefined, version: number): string | undefined {
  if (!iconUrl) return undefined
  return `${iconUrl}${iconUrl.includes('?') ? '&' : '?'}v=${version}`
}

interface MutationState {
  setLoading: (loading: boolean) => void
  bump: () => void
}

async function runMutation(
  task: () => Promise<unknown>,
  onFailure: (err: unknown) => void,
  state: MutationState,
) {
  state.setLoading(true)
  try {
    await task()
    state.bump()
  } catch (err) {
    onFailure(err)
  } finally {
    state.setLoading(false)
  }
}

function useIconMutation() {
  const [loading, setLoading] = useState(false)
  const [version, setVersion] = useState(0)
  const bump = () => setVersion((v) => v + 1)
  const mutate: Mutate = (task, onFailure) => runMutation(task, onFailure, { setLoading, bump })

  return { loading, version, mutate }
}

function useEmojiEditor(base: string, mutate: Mutate) {
  const [draft, setDraft] = useState('')
  const [open, setOpen] = useState(false)

  const submit = async () => {
    const value = draft.trim()
    if (!value) return
    await mutate(() => putEmoji(base, value), reportFailure('Failed to set emoji'))
    setDraft('')
    setOpen(false)
  }

  return { draft, setDraft, open, setOpen, submit }
}

function openFileChooser(fileRef: RefObject<HTMLInputElement | null>) {
  fileRef.current?.click()
}

async function uploadPickedImage(base: string, mutate: Mutate) {
  const selected = await pickDesktopImage()
  if (!selected) return
  await mutate(() => putIconFile(`${base}/icon`, selected), reportFailure(ICON_SET_FAILURE))
}

async function uploadChosenFile(base: string, mutate: Mutate, input: HTMLInputElement | null) {
  const file = input?.files?.[0]
  if (!input || !file) return
  await mutate(() => putImage(base, file), reportFailure(ICON_SET_FAILURE))
  input.value = ''
}

function useImageUpload(base: string, mutate: Mutate) {
  const fileRef = useRef<HTMLInputElement>(null)
  const pick = async () => (isTauri() ? uploadPickedImage(base, mutate) : openFileChooser(fileRef))
  const changeFile = () => uploadChosenFile(base, mutate, fileRef.current)

  return { fileRef, pick, changeFile }
}

function ActionButton({
  icon,
  label,
  variant = GHOST,
  disabled,
  onClick,
}: {
  icon: ReactNode
  label: string
  variant?: ActionVariant
  disabled: boolean
  onClick: () => void
}) {
  return (
    <Button
      variant={variant}
      size="xs"
      disabled={disabled}
      onClick={onClick}
      className={ACTION_CLASS}
    >
      {icon}
      {label}
    </Button>
  )
}

function IconTrigger({
  name,
  emoji,
  src,
  fallback,
  version,
  custom,
}: {
  name: string
  emoji?: string
  src?: string
  fallback: ReactNode
  version: number
  custom?: (version: number) => ReactNode
}) {
  if (custom) return custom(version)
  if (emoji) {
    return (
      <span className="inline-flex h-5 w-5 items-center justify-center text-lg leading-none">
        {emoji}
      </span>
    )
  }
  if (!src) return fallback
  return (
    <RepoAvatarImg
      src={src}
      alt={name}
      className="h-5 w-5 rounded-md object-cover"
      fallback={fallback}
    />
  )
}

function IconPreview({
  name,
  emoji,
  src,
  fallbackLarge,
}: {
  name: string
  emoji?: string
  src?: string
  fallbackLarge: ReactNode
}) {
  return (
    <div className="flex justify-center">
      <Avatar className="size-14 rounded-xl text-base">
        {emoji ? (
          <AvatarFallback className="rounded-xl bg-transparent text-2xl">{emoji}</AvatarFallback>
        ) : (
          <>
            {src && <AvatarImage src={src} alt={name} />}
            <AvatarFallback className="rounded-xl bg-transparent">{fallbackLarge}</AvatarFallback>
          </>
        )}
      </Avatar>
    </div>
  )
}

function EmojiRow({
  editor,
  loading,
}: {
  editor: ReturnType<typeof useEmojiEditor>
  loading: boolean
}) {
  const { draft, setDraft, submit } = editor
  const submitOnEnter = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter') void submit()
  }
  return (
    <div className="flex gap-1.5">
      <Input
        value={draft}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={submitOnEnter}
        placeholder="Type an emoji…"
        maxLength={EMOJI_MAX_LENGTH}
        className="h-7 flex-1 text-center text-base"
        autoFocus
      />
      <Button
        size="sm"
        className="h-7"
        disabled={!draft.trim() || loading}
        onClick={() => void submit()}
      >
        Set
      </Button>
    </div>
  )
}

function ActionRow({
  base,
  mutation,
  emojiEditor,
  upload,
  github,
}: {
  base: string
  mutation: ReturnType<typeof useIconMutation>
  emojiEditor: ReturnType<typeof useEmojiEditor>
  upload: ReturnType<typeof useImageUpload>
  github: boolean
}) {
  const { loading, mutate } = mutation
  const closeEmoji = () => emojiEditor.setOpen(false)
  const pickImage = () => {
    closeEmoji()
    void upload.pick()
  }
  const fetchGithub = () => {
    closeEmoji()
    void mutate(() => apiFetch(`${base}/icon/github`, { method: PUT }), notifyGithubAvatarFailure)
  }

  return (
    <div className="flex gap-1.5">
      <ActionButton
        icon={<UploadSimpleIcon className={ACTION_ICON_CLASS} />}
        label="Upload"
        disabled={loading}
        onClick={pickImage}
      />
      <ActionButton
        icon={<SmileyIcon className={ACTION_ICON_CLASS} />}
        label="Emoji"
        variant={emojiEditor.open ? 'secondary' : GHOST}
        disabled={loading}
        onClick={() => emojiEditor.setOpen((v) => !v)}
      />
      {github && (
        <ActionButton
          icon={<StarIcon className={ACTION_ICON_CLASS} />}
          label="GitHub"
          disabled={loading}
          onClick={fetchGithub}
        />
      )}
    </div>
  )
}

function ResetButton({
  base,
  mutation,
}: {
  base: string
  mutation: ReturnType<typeof useIconMutation>
}) {
  const reset = () =>
    void mutation.mutate(
      () => apiFetch(`${base}/icon`, { method: 'DELETE' }),
      reportFailure('Failed to reset icon'),
    )

  return (
    <Button
      variant={GHOST}
      size="xs"
      disabled={mutation.loading}
      onClick={reset}
      className="w-full gap-1 text-muted-foreground/60 hover:text-destructive"
    >
      <TrashIcon className={ACTION_ICON_CLASS} />
      Reset to default
    </Button>
  )
}

function IconPanel({
  base,
  mutation,
  emojiEditor,
  upload,
  preview,
  github,
  resettable,
}: {
  base: string
  mutation: ReturnType<typeof useIconMutation>
  emojiEditor: ReturnType<typeof useEmojiEditor>
  upload: ReturnType<typeof useImageUpload>
  preview: ReactNode
  github: boolean
  resettable: boolean
}) {
  return (
    <div className="flex flex-col gap-3 p-3">
      <p className="text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
        Icon
      </p>
      {preview}
      <input
        ref={upload.fileRef}
        type="file"
        accept="image/png,image/jpeg,image/webp"
        className="hidden"
        onChange={upload.changeFile}
      />
      <ActionRow
        base={base}
        mutation={mutation}
        emojiEditor={emojiEditor}
        upload={upload}
        github={github}
      />
      {emojiEditor.open && <EmojiRow editor={emojiEditor} loading={mutation.loading} />}
      {resettable && <ResetButton base={base} mutation={mutation} />}
    </div>
  )
}

interface IconPopoverProps {
  base: string
  name: string
  emoji?: string
  iconUrl?: string
  fallback: ReactNode
  fallbackLarge: ReactNode
  trigger?: (version: number) => ReactNode
  github?: boolean
}

function IconPopoverTrigger({ name, children }: { name: string; children: ReactNode }) {
  return (
    <PopoverTrigger
      aria-label={`Edit ${name} icon`}
      className="group/entity-icon relative inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md align-middle outline-none focus-visible:ring-2 focus-visible:ring-ring"
      onClick={(e) => e.stopPropagation()}
      onPointerDown={(e) => e.stopPropagation()}
    >
      {children}
      <span className="pointer-events-none absolute inset-0 hidden items-center justify-center rounded-md bg-black/45 group-hover/entity-icon:flex">
        <PencilSimpleIcon className="size-2.5 text-white" />
      </span>
    </PopoverTrigger>
  )
}

export function IconPopover({
  base,
  name,
  emoji,
  iconUrl,
  fallback,
  fallbackLarge,
  trigger,
  github = false,
}: IconPopoverProps) {
  const mutation = useIconMutation()
  const emojiEditor = useEmojiEditor(base, mutation.mutate)
  const upload = useImageUpload(base, mutation.mutate)
  const src = versionedUrl(iconUrl, mutation.version)
  const preview = <IconPreview name={name} emoji={emoji} src={src} fallbackLarge={fallbackLarge} />

  return (
    <Popover>
      <IconPopoverTrigger name={name}>
        <IconTrigger
          name={name}
          emoji={emoji}
          src={src}
          fallback={fallback}
          version={mutation.version}
          custom={trigger}
        />
      </IconPopoverTrigger>
      <PopoverContent
        side="right"
        align="start"
        className="w-64 p-0"
        onClick={(e) => e.stopPropagation()}
      >
        <IconPanel
          base={base}
          mutation={mutation}
          emojiEditor={emojiEditor}
          upload={upload}
          preview={preview}
          github={github}
          resettable={Boolean(emoji || iconUrl)}
        />
      </PopoverContent>
    </Popover>
  )
}
