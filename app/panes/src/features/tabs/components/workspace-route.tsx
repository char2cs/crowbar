const ROUTE_SEPARATOR = <span className="shrink-0">/</span>

export function WorkspaceRoute({
  repoName,
  parentBranch,
  branch,
}: {
  repoName: string | undefined
  parentBranch: string | undefined
  branch: string
}) {
  const parent = parentBranch && parentBranch !== branch ? parentBranch : null
  return (
    <span data-testid="chat-branch-header-route" className="flex min-w-0 items-center">
      {repoName && (
        <>
          <span className="min-w-0 shrink-[1000] truncate">{repoName}</span>
          {ROUTE_SEPARATOR}
        </>
      )}
      {parent && (
        <>
          <span className="min-w-0 shrink-[1000] truncate">{parent}</span>
          {ROUTE_SEPARATOR}
        </>
      )}
      <span className="min-w-0 truncate">{branch}</span>
    </span>
  )
}
