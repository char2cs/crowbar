interface ReadProblemProps {
  said: string
  onRetry(): void
}

export function ReadProblem({ said, onRetry }: ReadProblemProps) {
  return (
    <p className="ch-problem" role="alert">
      <span>{said}</span>
      <button type="button" className="ch-link" onClick={onRetry}>
        Try again
      </button>
    </p>
  )
}
