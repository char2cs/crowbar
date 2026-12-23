import { useState, type ReactNode } from 'react'
import { cn } from '@/lib/styling/class-names'

interface RepoAvatarImgProps {
  src: string
  alt: string
  className?: string
  fallback: ReactNode
}

function RepoAvatarImgAttempt({ src, alt, className, fallback }: RepoAvatarImgProps) {
  const [errored, setErrored] = useState(false)
  if (errored) return <>{fallback}</>
  return (
    <img
      src={src}
      alt={alt}
      draggable={false}
      className={cn('block', className)}
      onError={() => setErrored(true)}
    />
  )
}

export function RepoAvatarImg(props: RepoAvatarImgProps) {
  return <RepoAvatarImgAttempt key={props.src} {...props} />
}
