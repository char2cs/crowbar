const HINTS = [
  { name: 'Goal', sentence: 'What is different when this is finished.' },
  { name: 'Where', sentence: 'Files, screens or branches involved. Type @ to point at one.' },
  { name: 'Keep', sentence: 'What must not change, and how you will check the result.' },
]

export function NewThreadHints({ id }: { id: string }) {
  return (
    <dl id={id} className="thread-hints" aria-hidden="true">
      {HINTS.map(({ name, sentence }) => (
        <div key={name}>
          <dt>{name}</dt>
          <dd>{sentence}</dd>
        </div>
      ))}
    </dl>
  )
}
