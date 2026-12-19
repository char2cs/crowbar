import { describe, expect, it } from 'vitest'
import { newThreadGreeting } from '@/features/agent/chat/empty/new-thread-greeting'

const rolls = (...values: number[]) => {
  let next = 0
  return () => values[next++]
}

const pool = (now: Date, ...odds: number[]) =>
  new Set(Array.from({ length: 500 }, (_, i) => newThreadGreeting(now, rolls(...odds, i / 500))))

const PART_MARKERS = {
  morning: 'Rise and compile.',
  midday: 'Snack-sized task?',
  afternoon: 'Second wind?',
  evening: 'Evening shift?',
  night: 'Save often. Sleep eventually?',
}

const WEDNESDAY = (hour: number, minute = 0) => new Date(2026, 10, 25, hour, minute)
const COMMON = 0.5
const DATED = 0

describe('newThreadGreeting', () => {
  it.each([
    [4, 59, 'night'],
    [5, 0, 'morning'],
    [10, 59, 'morning'],
    [11, 0, 'midday'],
    [13, 59, 'midday'],
    [14, 0, 'afternoon'],
    [17, 59, 'afternoon'],
    [18, 0, 'evening'],
    [22, 59, 'evening'],
    [23, 0, 'night'],
    [0, 0, 'night'],
  ] as const)('draws %i:%i from the %s lines, with the weekday and anytime ones', (h, m, part) => {
    const lines = pool(WEDNESDAY(h, m), COMMON)

    expect(Object.values(PART_MARKERS).filter((line) => lines.has(line))).toEqual([
      PART_MARKERS[part],
    ])
    expect(lines).toContain('Midweek. Still on track?')
    expect(lines).toContain('What needs doing?')
  })

  it.each([
    [23, 'Monday. We go again.'],
    [24, 'Tuesday: the quiet achiever.'],
    [25, 'Midweek. Still on track?'],
    [26, 'Almost Friday. Finish something?'],
    [27, 'Friday. Small diffs only.'],
    [28, 'Sunday refactor?'],
    [29, 'Sunday refactor?'],
  ])('adds the weekday lines on November %i', (day, line) => {
    expect(pool(new Date(2026, 10, day, 12), COMMON)).toContain(line)
  })

  it.each([
    ['Christmas', new Date(2026, 11, 25), ['Merry Christmas. Unwrap a bug?']],
    [
      'a day with two entries',
      new Date(2026, 10, 19),
      ["GTA VI day. You're here? Respect.", 'Half-Life day. Rise and shine.'],
    ],
    ['a leap day', new Date(2028, 1, 29), ['Leap day. Did you handle it?']],
    ['the 256th day', new Date(2026, 8, 13), ["Happy Programmer's Day."]],
    [
      'the 256th day of a leap year',
      new Date(2028, 8, 12, 23, 59),
      ["Happy Programmer's Day.", "Steam's birthday. Updating... please wait."],
    ],
    ['a Friday 13th', new Date(2026, 10, 13), ['Friday the 13th. Commit with care.']],
  ])('has the date lines of %s', (_, now, lines) => {
    expect([...pool(now, DATED)].sort()).toEqual(lines)
  })

  it.each([
    ['the day after the 256th day in a leap year', new Date(2028, 8, 13)],
    ['a 13th that is no Friday', new Date(2026, 9, 13)],
    ['a Friday that is no 13th', new Date(2026, 10, 20)],
  ])('has no date line on %s', (_, now) => {
    expect(pool(now, DATED)).not.toContain("Happy Programmer's Day.")
    expect(pool(now, DATED)).not.toContain('Friday the 13th. Commit with care.')
  })

  it.each([
    [[0.2499], 'Merry Christmas. Unwrap a bug?', true],
    [[0.25, COMMON], 'Merry Christmas. Unwrap a bug?', false],
    [[0.25, COMMON], 'Who hurt the build?', true],
    [[0.25, 0.1999], 'Hello there.', true],
  ])('on a date day rolling %j offers %s: %s', (odds, line, offered) => {
    expect(pool(new Date(2026, 11, 25), ...odds).has(line)).toBe(offered)
  })

  it.each([
    [0.1999, true],
    [0.2, false],
  ])('on any other day takes the games and memes at a roll of %f: %s', (odds, games) => {
    const lines = pool(WEDNESDAY(12), odds)

    expect(lines.has("Remove any doubts in your head. It's us or them.")).toBe(games)
    expect(lines.has('Hello there.')).toBe(games)
    expect(lines.has('What needs doing?')).toBe(!games)
    expect(lines.has('Snack-sized task?')).toBe(!games)
  })
})
