import { tool } from './tool.mjs'

const UNITS = { B: 1 / 1024 / 1024, KB: 1 / 1024, MB: 1, GB: 1024 }
const SAMPLE_SECONDS = 5

export async function memoryOf(pid) {
  return megabytesIn(await tool('footprint', ['-p', String(pid)]))
}

export async function processorOf(pid) {
  const args = ['-l', '2', '-s', String(SAMPLE_SECONDS), '-pid', String(pid), '-stats', 'pid,cpu']
  return percentIn(await tool('top', args), pid)
}

export function megabytesIn(report) {
  const [, amount, unit] = report.match(/Footprint:\s+([\d.]+)\s+([KMG]?B)\b/) ?? []
  if (!unit) throw new Error(`footprint did not say how much the app holds:\n${report}`)
  return Number(amount) * UNITS[unit]
}

export function percentIn(report, pid) {
  const samples = report.matchAll(new RegExp(`^\\s*${pid}\\*?\\s+([\\d.]+)`, 'gm'))
  const last = [...samples].at(-1)
  if (!last) throw new Error(`top did not show the app:\n${report}`)
  return Number(last[1])
}
