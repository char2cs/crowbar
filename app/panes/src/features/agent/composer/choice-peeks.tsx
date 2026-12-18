export function ChoicePeeks({ ahead }: { ahead: number }) {
  return (
    <>
      {ahead > 1 && <div className="rq-peek" data-far="" aria-hidden="true" />}
      {ahead > 0 && <div className="rq-peek" aria-hidden="true" />}
    </>
  )
}
