const PROMPTS = [
  ['GOAL', 'What is different when this is finished.'],
  ['WHERE', 'Files, screens or branches involved. Type @ to point at one.'],
  ['KEEP', 'What must not change, and how you will check the result.'],
] as const

export function GhostPrompts() {
  return (
    <dl className="ghosts">
      {PROMPTS.map(([label, hint]) => (
        <div key={label}>
          <dt>{label}</dt>
          <dd>{hint}</dd>
        </div>
      ))}
    </dl>
  )
}
