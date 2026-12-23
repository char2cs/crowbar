import {
  ANYTIME,
  CALENDAR,
  DAY_PARTS,
  FRIDAY_THE_13TH,
  GAMES_AND_MEMES,
  NIGHT,
  PROGRAMMERS_DAY,
  WEEKDAYS,
} from '@/features/agent/chat/empty/new-thread-greetings'

const PROGRAMMERS_DAY_OF_YEAR = 256
const FRIDAY = 5
const UNLUCKY_DATE = 13
const MS_PER_DAY = 86_400_000
const DATED_ONE_IN = 4
const GAMES_ONE_IN = 5
const DATED_ODDS = 1 / DATED_ONE_IN
const GAMES_ODDS = 1 / GAMES_ONE_IN

function dayOfYear(now: Date): number {
  const year = now.getFullYear()
  const today = Date.UTC(year, now.getMonth(), now.getDate())
  return (today - Date.UTC(year, 0, 0)) / MS_PER_DAY
}

function datedLines(now: Date): string[] {
  const lines = [...(CALENDAR[`${now.getMonth() + 1}/${now.getDate()}`] ?? [])]
  if (dayOfYear(now) === PROGRAMMERS_DAY_OF_YEAR) lines.push(PROGRAMMERS_DAY)
  const unlucky = now.getDay() === FRIDAY && now.getDate() === UNLUCKY_DATE
  if (unlucky) lines.push(FRIDAY_THE_13TH)
  return lines
}

function everydayLines(now: Date): string[] {
  const part = DAY_PARTS.find(({ from }) => now.getHours() >= from)
  return [...(part?.lines ?? NIGHT), ...WEEKDAYS[now.getDay()], ...ANYTIME]
}

function poolFor(now: Date, random: () => number): string[] {
  const dated = datedLines(now)
  if (dated.length > 0 && random() < DATED_ODDS) return dated
  return random() < GAMES_ODDS ? GAMES_AND_MEMES : everydayLines(now)
}

export function newThreadGreeting(now: Date, random: () => number): string {
  const pool = poolFor(now, random)
  return pool[Math.floor(random() * pool.length)]
}
