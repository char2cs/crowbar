import { ANSWER, THREADS } from '../../computer/household.mjs'
import { id, row, words } from '../../driver/target.mjs'
import { isMeasuredBy, lostIn, tellTrails, worstOf, wrongIn } from '../../film/trail.mjs'
import { start } from '../../moves/connect.mjs'
import { PAPER, inThread, openThread } from '../../moves/walk.mjs'

const MOST_APART = 1
const LEAST_ALL_THE_WAY = [2, 2, 2]
const LEAST_HALF_WAY = [2, 2, 0]
const TO_STAND = 0.3

export default {
  name: 'slides-on-web',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openThread(phone, THREADS.finished)
    await phone.see(PAPER)
    await inStep(scene, ['half-way-and-back', LEAST_HALF_WAY], async () => {
      await phone.slide('right', { returns: true, rests: TO_STAND })
      await phone.see(inThread(THREADS.finished))
    })
    await inStep(scene, ['to-the-code-and-back', LEAST_ALL_THE_WAY], async () => {
      await phone.slide('left')
      await phone.see(id('title-code'))
      await phone.slide('right')
      await phone.see(PAPER)
    })
    await inStep(scene, ['back-to-the-list', LEAST_ALL_THE_WAY], async () => {
      await phone.slide('right')
      await phone.see(row(THREADS.finished))
    })
  },
}

async function inStep({ phone, film }, [name, least], slide) {
  phone.step(`film the slide ${name}`)
  const { area } = await phone.list()
  const ours = (await phone.read(inThread(THREADS.finished))).area
  const web = (await phone.read(words(ANSWER))).area
  const filmed = film(name)
  await filmed.start()
  await slide().finally(() => filmed.stop())
  const trails = await filmed.trails({ ours, web, points: area.width })
  const wrong = wrongIn(trails, MOST_APART)
  if (!wrong.length && isMeasuredBy(trails, least)) return
  const shown = wrong.length ? [worstOf(wrong)] : lostIn(trails).slice(0, 1)
  const kept = await Promise.all(shown.map(({ frame }) => filmed.picture(frame)))
  const told = [
    `${name}: ${tellTrails(trails, MOST_APART)}`,
    `to be measured at least: ${least.join(', ')}`,
    ...kept.map((file) => `kept: ${file}`),
  ]
  throw new Error(told.join('\n'))
}
