const UNREADABLE = "Git can't read this workspace"

export function GitError({ reason }: { reason: string }) {
  return (
    <div className="ch-error" role="alert">
      <p className="ch-error-title">{UNREADABLE}</p>
      <p className="ch-error-reason">{reason}</p>
    </div>
  )
}
