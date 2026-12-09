import { useState } from 'react'

const INITIAL_COUNT = 2

const FALLBACK_NAME = 'U'

interface AvatarProps {
  name: string
  src?: string | null
}

export function Avatar({ name, src }: AvatarProps) {
  const [failedSrc, setFailedSrc] = useState<string | null>(null)
  const initials = (name || FALLBACK_NAME).slice(0, INITIAL_COUNT).toUpperCase()
  const showImage = Boolean(src) && failedSrc !== src
  return (
    <span className="rv-avatar">
      {showImage ? (
        <img src={src ?? undefined} alt={name} onError={() => setFailedSrc(src ?? null)} />
      ) : (
        <span aria-hidden>{initials}</span>
      )}
    </span>
  )
}
