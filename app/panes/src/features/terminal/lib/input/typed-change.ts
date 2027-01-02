const segmenter = new Intl.Segmenter()

const graphemes = (text: string) => [...segmenter.segment(text)].map((part) => part.segment)

export function typedChange(before: string, after: string) {
  const old = graphemes(before)
  const next = graphemes(after)
  const changed = old.findIndex((part, index) => part !== next[index])
  const kept = changed === -1 ? old.length : changed
  return { erased: old.length - kept, added: next.slice(kept).join('') }
}
