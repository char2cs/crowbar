const KEYED_OPTION_LIMIT = 9

export function ChoiceOptionKey({ place }: { place: number }) {
  if (place >= KEYED_OPTION_LIMIT) return null
  return (
    <kbd className="choice-key" aria-hidden="true">
      {place + 1}
    </kbd>
  )
}
