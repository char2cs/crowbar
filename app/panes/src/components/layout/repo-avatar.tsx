import { RepoAvatarImg } from './repo-avatar-img'
import { cn } from '@/lib/utils'

const EMOJI_PREFIX = 'emoji:'

type RepoAvatarData = { url?: string; label: string; color: string }

const sizeClasses = {
  sm: { box: 'h-4 w-4', text: 'text-[10px]', emoji: 'text-xs' },
  lg: { box: 'h-5 w-5', text: 'text-[11px]', emoji: 'text-sm' },
  xl: { box: 'h-6 w-6', text: 'text-[13px]', emoji: 'text-lg' },
}

export function RepoAvatar({
  avatar,
  name,
  size = 'sm',
}: {
  avatar: RepoAvatarData
  name: string
  size?: 'sm' | 'lg' | 'xl'
}) {
  const { box, text, emoji } = sizeClasses[size]
  if (avatar.url?.startsWith(EMOJI_PREFIX)) {
    return (
      <span
        className={cn('inline-flex shrink-0 items-center justify-center leading-none', box, emoji)}
      >
        {avatar.url.slice(EMOJI_PREFIX.length)}
      </span>
    )
  }
  const letterFallback = (
    <span
      className={cn(
        'inline-flex shrink-0 items-center justify-center rounded-sm px-0.5 font-bold text-primary-foreground',
        box,
        text,
        avatar.color,
      )}
    >
      {avatar.label}
    </span>
  )
  if (avatar.url) {
    return (
      <RepoAvatarImg
        src={avatar.url}
        alt={name}
        className={cn('shrink-0 rounded-sm object-cover', box)}
        fallback={letterFallback}
      />
    )
  }
  return letterFallback
}
