interface MatchState {
  matched: number
  score: number
  streak: number
}

function miss(state: MatchState) {
  state.streak = 0
}

function hit(state: MatchState) {
  state.matched += 1
  state.streak += 1
  state.score += state.streak
}

export function fuzzyScore(query: string, text: string): number {
  if (!query) return 1
  const q = query.toLowerCase()
  const state: MatchState = { matched: 0, score: 0, streak: 0 }
  for (const unit of text.toLowerCase().split('')) {
    if (state.matched === q.length) break
    const step = unit === q[state.matched] ? hit : miss
    step(state)
  }
  return state.matched === q.length ? state.score + 1 : 0
}
