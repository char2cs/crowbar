import { THREADS } from '../../computer/household.mjs'
import { id } from '../../driver/target.mjs'
import { start } from '../../moves/connect.mjs'
import {
  EAR,
  RETURN,
  TERMINAL,
  makeEar,
  openCode,
  openTerminal,
  pressKey,
  run,
  writes,
} from '../../moves/code.mjs'
import { inThread, openThread } from '../../moves/walk.mjs'

const LINES = 5000

export default {
  name: 'terminal',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    await makeEar(scene)
    await start(scene)
    await openThread(phone, THREADS.resting)
    await openCode(phone)
    await openTerminal(phone)
    await useTheKeys(scene)
    phone.step('a long output')
    const long = `KEPT=heron; seq 1 ${LINES}; echo end > ${EAR}`
    await writes(scene, 'end', () => run(phone, long))
    await phone.pull('down')
    await phone.see(TERMINAL)
    phone.step('turn to the chat and back')
    await phone.tap(id('back-code'))
    await phone.see(inThread(THREADS.resting))
    await openCode(phone)
    await phone.see(TERMINAL)
    await phone.tap(TERMINAL)
    await writes(scene, 'heron', () => run(phone, `echo $KEPT > ${EAR}`))
  },
}

async function useTheKeys(scene) {
  const { phone } = scene
  await writes(scene, 'twice', () => run(phone, `echo twice > ${EAR}`))
  phone.step('the arrow brings the last command back')
  await writes(scene, 'twice', async () => {
    await pressKey(phone, 'up')
    await phone.type(RETURN)
  })
  phone.step('a sign, and control with a letter')
  await writes(scene, 'piped', async () => {
    await phone.type('echo piped ')
    await pressKey(phone, '|')
    await run(phone, ` cat > ${EAR}`)
  })
  await run(phone, 'cat')
  await pressKey(phone, 'control')
  await phone.type('c')
  await writes(scene, 'free', () => run(phone, `echo free > ${EAR}`))
}
