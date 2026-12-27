interface FileNameProps {
  path: string
  oldPath?: string
}

export function FileName({ path, oldPath }: FileNameProps) {
  return (
    <span className="rv-file-name" title={oldPath ? `${oldPath} → ${path}` : path}>
      <bdi>
        {oldPath && <span className="rv-file-was">{oldPath} → </span>}
        {path}
      </bdi>
    </span>
  )
}
