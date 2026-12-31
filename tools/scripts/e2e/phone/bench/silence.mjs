const WORDS_TOLD = 8
const FRAMES_TOLD = 12
const GRAPH = 'Call graph:'
const THREAD = /^\s+\d+ Thread_/
const STEP = /^\s*t =/
const NOTHING = ['  nothing is known']

export function lastWordsOf(log) {
  const steps = log.split('\n').filter((line) => STEP.test(line))
  return told(steps.slice(-WORDS_TOLD))
}

export function mainThreadIn(sample) {
  const [, graph = ''] = sample.split(GRAPH)
  const [first, ...rest] = graph.split('\n').slice(1)
  const next = rest.findIndex((line) => THREAD.test(line) || !line.trim())
  const frames = [first, ...rest.slice(0, next < 0 ? rest.length : next)]
  return told(frames.filter(Boolean).slice(-FRAMES_TOLD))
}

const told = (lines) => (lines.length ? lines.map((line) => `  ${line.trim()}`) : NOTHING)
