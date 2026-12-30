import { useEffect, useState, type ReactNode } from 'react'
import { apiUrl } from '@/lib/api/fetch'
import { fetchDataUrl } from '@/lib/api/fetch-data-url'

interface RowPictureProps {
  path: string
  className?: string
  fallback: ReactNode
}

async function readPicture(path: string, signal: AbortSignal): Promise<string | null> {
  return fetchDataUrl(apiUrl(path), signal)
}

function Picture({ path, className, fallback }: RowPictureProps) {
  const [url, setUrl] = useState<string | null>(null)
  useEffect(() => {
    const gone = new AbortController()
    void readPicture(path, gone.signal).then(setUrl, () => setUrl(null))
    return () => gone.abort()
  }, [path])
  if (!url) return <>{fallback}</>
  return <img src={url} alt="" className={className} />
}

export function RowPicture(props: RowPictureProps) {
  return <Picture key={props.path} {...props} />
}
