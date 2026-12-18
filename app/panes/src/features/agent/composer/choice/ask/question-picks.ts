const DIGIT_KEY = /^[1-9]$/

export function toggledPicks(picks: string[], id: string): string[] {
  return picks.includes(id) ? picks.filter((pick) => pick !== id) : [...picks, id]
}

export function digitIndex(key: string): number | undefined {
  return DIGIT_KEY.test(key) ? Number(key) - 1 : undefined
}
