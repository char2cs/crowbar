import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const config = JSON.parse(readFileSync(join(here, 'icons.json'), 'utf8'))
const defs = join(here, '../../../panes/node_modules/@phosphor-icons/react/dist/defs')
const sources = join(here, '../../ios/Sources')
const swiftNames = { At: 'atSign', X: 'xMark' }
const groups = [['First', 0, 20], ['Second', 20, 28], ['Third', 28, Infinity]]
const wrapWidth = 93

const num = (n) => String(Math.round(n * 1000) / 1000)

function normalise(d) {
  const tokens = d.match(/[a-zA-Z]|-?\d*\.?\d+(?:e-?\d+)?/g) ?? []
  const res = []
  let i = 0, cmd = '', x = 0, y = 0, sx = 0, sy = 0, lcx = 0, lcy = 0, lastC = false, lqx = 0, lqy = 0, lastQ = false
  const next = () => parseFloat(tokens[i++])
  const flag = () => {
    const t = tokens[i]
    if (t.length > 1 && /^[01]/.test(t) && !t.includes('.')) {
      tokens[i] = t.slice(1)
      return parseInt(t[0])
    }
    i++
    return parseInt(t)
  }
  const C = (a, b, c, e, f, g) => { res.push(`C${num(a)} ${num(b)} ${num(c)} ${num(e)} ${num(f)} ${num(g)}`); lcx = c; lcy = e; x = f; y = g; lastC = true; lastQ = false }
  const arc = (rx, ry, phi, fa, fs, ex, ey) => {
    if (rx === 0 || ry === 0) { res.push(`L${num(ex)} ${num(ey)}`); x = ex; y = ey; return }
    const p = (phi * Math.PI) / 180, cp = Math.cos(p), sp = Math.sin(p)
    const dx = (x - ex) / 2, dy = (y - ey) / 2
    const x1 = cp * dx + sp * dy, y1 = -sp * dx + cp * dy
    rx = Math.abs(rx); ry = Math.abs(ry)
    const lam = (x1 * x1) / (rx * rx) + (y1 * y1) / (ry * ry)
    if (lam > 1) { rx *= Math.sqrt(lam); ry *= Math.sqrt(lam) }
    const sgn = fa === fs ? -1 : 1
    const num2 = rx * rx * ry * ry - rx * rx * y1 * y1 - ry * ry * x1 * x1
    const co = sgn * Math.sqrt(Math.max(0, num2 / (rx * rx * y1 * y1 + ry * ry * x1 * x1)))
    const cxp = (co * rx * y1) / ry, cyp = (-co * ry * x1) / rx
    const cx = cp * cxp - sp * cyp + (x + ex) / 2, cy = sp * cxp + cp * cyp + (y + ey) / 2
    const ang = (ux, uy, vx, vy) => Math.atan2(ux * vy - uy * vx, ux * vx + uy * vy)
    let th1 = ang(1, 0, (x1 - cxp) / rx, (y1 - cyp) / ry)
    let dth = ang((x1 - cxp) / rx, (y1 - cyp) / ry, (-x1 - cxp) / rx, (-y1 - cyp) / ry)
    if (!fs && dth > 0) dth -= 2 * Math.PI
    if (fs && dth < 0) dth += 2 * Math.PI
    const n = Math.ceil(Math.abs(dth) / (Math.PI / 2) - 1e-9), step = dth / n
    const k = (4 / 3) * Math.tan(step / 4)
    for (let s = 0; s < n; s++) {
      const a1 = th1 + s * step, a2 = a1 + step
      const pt = (a, ox, oy) => [cx + rx * Math.cos(a) * cp - ry * Math.sin(a) * sp + ox, cy + rx * Math.cos(a) * sp + ry * Math.sin(a) * cp + oy]
      const d1 = (a) => [-rx * Math.sin(a) * cp - ry * Math.cos(a) * sp, -rx * Math.sin(a) * sp + ry * Math.cos(a) * cp]
      const [p1x, p1y] = pt(a1, 0, 0), [p2x, p2y] = pt(a2, 0, 0)
      const [t1x, t1y] = d1(a1), [t2x, t2y] = d1(a2)
      C(p1x + k * t1x, p1y + k * t1y, p2x - k * t2x, p2y - k * t2y, s === n - 1 ? ex : p2x, s === n - 1 ? ey : p2y)
    }
  }
  while (i < tokens.length) {
    if (/[a-zA-Z]/.test(tokens[i])) cmd = tokens[i++]
    const rel = cmd === cmd.toLowerCase(), up = cmd.toUpperCase()
    const ox = rel ? x : 0, oy = rel ? y : 0
    if (up === 'M') { x = next() + ox; y = next() + oy; sx = x; sy = y; res.push(`M${num(x)} ${num(y)}`); cmd = rel ? 'l' : 'L'; lastC = lastQ = false }
    else if (up === 'L') { x = next() + ox; y = next() + oy; res.push(`L${num(x)} ${num(y)}`); lastC = lastQ = false }
    else if (up === 'H') { x = next() + ox; res.push(`L${num(x)} ${num(y)}`); lastC = lastQ = false }
    else if (up === 'V') { y = next() + oy; res.push(`L${num(x)} ${num(y)}`); lastC = lastQ = false }
    else if (up === 'C') { const a = next() + ox, b = next() + oy, c = next() + ox, e = next() + oy, f = next() + ox, g = next() + oy; C(a, b, c, e, f, g) }
    else if (up === 'S') { const a = lastC ? 2 * x - lcx : x, b = lastC ? 2 * y - lcy : y, c = next() + ox, e = next() + oy, f = next() + ox, g = next() + oy; C(a, b, c, e, f, g) }
    else if (up === 'Q' || up === 'T') {
      let qx, qy
      if (up === 'Q') { qx = next() + ox; qy = next() + oy } else { qx = lastQ ? 2 * x - lqx : x; qy = lastQ ? 2 * y - lqy : y }
      const ex = next() + ox, ey = next() + oy
      C(x + (2 / 3) * (qx - x), y + (2 / 3) * (qy - y), ex + (2 / 3) * (qx - ex), ey + (2 / 3) * (qy - ey), ex, ey)
      lqx = qx; lqy = qy; lastQ = true; lastC = false
    }
    else if (up === 'A') { const rx = next(), ry = next(), phi = next(), fa = flag(), fs = flag(), ex = next() + ox, ey = next() + oy; arc(rx, ry, phi, fa, fs, ex, ey); lastC = lastQ = false }
    else if (up === 'Z') { res.push('Z'); x = sx; y = sy; lastC = lastQ = false }
    else throw new Error(`unsupported path command ${cmd}`)
  }
  return res.join(' ')
}

function phosphorPaths(name, weight) {
  const src = readFileSync(join(defs, `${name}.es.js`), 'utf8')
  const at = src.indexOf(`"${weight}",`)
  if (at < 0) throw new Error(`${name} has no ${weight}`)
  const rest = src.slice(at + weight.length + 3)
  const end = rest.search(/\n  \],?\n/)
  const block = rest.slice(0, end < 0 ? undefined : end)
  const paths = [...block.matchAll(/\bd: "([^"]+)"/g)].map((m) => m[1])
  if (!paths.length) throw new Error(`${name} ${weight}: no paths`)
  return paths.map(normalise)
}

const lowerFirst = (s) => s[0].toLowerCase() + s.slice(1)
const swiftName = (name) => swiftNames[name] ?? lowerFirst(name)
const entries = []
for (const [name, weight] of config.phosphor) {
  entries.push({ name, viewBox: 256, stroke: 0, paths: [phosphorPaths(name, weight).join(' ')] })
}
for (const [name, icon] of Object.entries(config.custom)) {
  entries.push({ name, viewBox: icon.viewBox, stroke: icon.stroke, paths: icon.paths.map(normalise) })
}

function wrap(path) {
  const rows = []
  let row = ''
  for (const word of path.split(' ')) {
    if (row && `    ${row} ${word} \\`.length > wrapWidth) {
      rows.push(`${row} \\`)
      row = word
    } else {
      row = row ? `${row} ${word}` : word
    }
  }
  rows.push(row)
  return rows.map((r) => `    ${r}`)
}

const literal = (name, path) => [`  static let ${name} = """`, ...wrap(path), '    """']

function constants(entry) {
  const name = swiftName(entry.name)
  if (entry.paths.length === 1) return [literal(name, entry.paths[0])]
  const parts = entry.paths.map((p, n) => literal(`${name}${n}`, p))
  const list = entry.paths.map((_, n) => `${name}${n}`).join(', ')
  return [...parts, [`  static let ${name} = [${list}]`]]
}

const files = new Map()
groups.forEach(([group, from, to]) => {
  const blocks = entries.slice(from, to).flatMap(constants)
  const body = blocks.map((b) => b.join('\n')).join('\n\n')
  files.set(`CrowbarIconPaths${group}.swift`, `enum CrowbarIconPaths${group} {\n${body}\n}\n`)
})

const phosphor = entries.filter((e) => e.viewBox === 256)
const groupOf = (index) => groups.find(([, from, to]) => index >= from && index < to)[0]
const phosphorRows = phosphor.map((e) => `    .${swiftName(e.name)}: CrowbarIconPaths${groupOf(entries.indexOf(e))}.${swiftName(e.name)},`)
const custom = entries.filter((e) => e.viewBox !== 256)
const customName = swiftName(custom[0].name)
files.set('CrowbarIcon.swift', [
  'enum CrowbarIcon: String, CaseIterable {',
  ...entries.map((e) => `  case ${swiftName(e.name)} = "${e.name}"`),
  '}',
  '',
  'private let phosphorViewBox: Double = 256',
  'private let phosphorStroke: Double = 0',
  `private let chromeViewBox: Double = ${custom[0].viewBox}`,
  `private let chromeStroke: Double = ${custom[0].stroke}`,
  '',
  'private func phosphorArt(_ paths: [String]) -> CrowbarIconArt {',
  '  CrowbarIconArt(viewBox: phosphorViewBox, stroke: phosphorStroke, paths: paths)',
  '}',
  '',
  'private func chromeArt(_ paths: [String]) -> CrowbarIconArt {',
  '  CrowbarIconArt(viewBox: chromeViewBox, stroke: chromeStroke, paths: paths)',
  '}',
  '',
  'extension CrowbarIcon {',
  '  var art: CrowbarIconArt {',
  `    if self == .${customName} { return chromeArt(CrowbarIconPaths${groupOf(entries.indexOf(custom[0]))}.${customName}) }`,
  '    guard let path = Self.phosphorPaths[self] else { preconditionFailure("no art for \\(rawValue)") }',
  '    return phosphorArt([path])',
  '  }',
  '',
  '  private static let phosphorPaths: [CrowbarIcon: String] = [',
  ...phosphorRows,
  '  ]',
  '}',
  '',
].join('\n'))

if (process.argv.includes('--check')) {
  const stale = [...files].filter(([file, text]) => {
    try { return readFileSync(join(sources, file), 'utf8') !== text } catch { return true }
  })
  if (stale.length) { console.error(`stale: ${stale.map(([f]) => f).join(', ')}; run node scripts/gen-icons.mjs`); process.exit(1) }
  console.log('icon sources are up to date')
} else {
  for (const [file, text] of files) writeFileSync(join(sources, file), text)
  console.log(`wrote ${files.size} files (${entries.length} icons)`)
}
