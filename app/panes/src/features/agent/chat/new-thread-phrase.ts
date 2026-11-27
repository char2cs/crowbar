const PHRASES = [
  'What’s on your mind?',
  'What are we building?',
  'Where shall we start?',
  'What needs doing?',
  'Got something broken?',
] as const

export function newThreadPhrase(random: () => number): string {
  return PHRASES[Math.floor(random() * PHRASES.length)]
}
