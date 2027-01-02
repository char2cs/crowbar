import { openDockPage } from '../lib/dock-page.mjs'
import { assertEqual } from '../lib/wait.mjs'

const WIDTHS = Array.from({ length: 51 }, (_, at) => 20 + at)

const stack = (widths) => {
  window.dockPage.showShape('wave')
  const page = document.getElementById('dock-page')
  const wave = page.querySelector('[role="separator"] > *')
  if (!wave) return null
  page.style.background = 'white'
  page.replaceChildren(
    ...widths.map((width, at) => {
      const line = wave.cloneNode()
      line.style.cssText = `position:absolute;left:0;top:${at * 10}px;width:${width}px;background-color:black`
      return line
    }),
  )
  return true
}

const decode = (png) => {
  window.waveShot = new Image()
  window.waveShot.src = `data:image/png;base64,${png}`
  return true
}

const findGaps = (widths) => {
  const shot = window.waveShot
  if (!shot.complete) return null
  const ctx = new OffscreenCanvas(shot.width, shot.height).getContext('2d')
  ctx.drawImage(shot, 0, 0)
  const scale = shot.width / innerWidth
  const isBare = (x, top) => {
    const column = ctx.getImageData(x * scale, top * scale, scale, 9 * scale).data
    return !column.some((value, at) => at % 4 === 0 && value < 200)
  }
  const middle = (width) => Array.from({ length: width - 4 }, (_, x) => x + 2)
  return widths.filter((width, at) => middle(width).some((x) => isBare(x, at * 10)))
}

export async function checkWave(d) {
  await openDockPage(d)
  await d.until('the waves', stack, WIDTHS)
  await d.eval(decode, await d.picture())
  const gaps = await d.until('the picture of the waves', findGaps, WIDTHS)
  assertEqual(gaps.join(', '), '', 'the widths at which the wave has gaps')
}

export default { name: 'unbroken-wave', run: ({ d }) => checkWave(d) }
