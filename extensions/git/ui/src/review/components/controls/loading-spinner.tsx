interface LoadingSpinnerProps {
  label?: string
}

export function LoadingSpinner({ label = 'Loading' }: LoadingSpinnerProps) {
  return (
    <span role="status" className="rv-spinner-row">
      <span className="rv-spinner" aria-hidden />
      <span className="rv-text-sm">{label}</span>
    </span>
  )
}
