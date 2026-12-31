import { join } from 'node:path'
import { SPACES, THREADS } from '../../computer/household.mjs'
import { id } from '../../driver/target.mjs'
import { start } from '../../moves/connect.mjs'
import { TERMINAL, fileSays, openCode, openTerminal, run } from '../../moves/code.mjs'
import { inThread, openThread } from '../../moves/walk.mjs'

const LINES = 5000

export default {
  name: 'terminal',
  family: 'iPhone',
  async run(scene) {
    const { phone, computer } = scene
    const file = (name) => join(computer.folder, SPACES[0].toLowerCase(), name)
    await start(scene)
    await openThread(phone, THREADS.resting)
    await openCode(phone)
    await openTerminal(phone)
    await useTheKeys(phone, file)
    phone.step('a long output')
    await run(phone, `KEPT=heron; seq 1 ${LINES}; echo end > long.txt`)
    await fileSays(file('long.txt'), 'end')
    await phone.pull('down')
    await phone.see(TERMINAL)
    phone.step('turn to the chat and back')
    await phone.tap(id('back-code'))
    await phone.see(inThread(THREADS.resting))
    await openCode(phone)
    await phone.see(TERMINAL)
    await phone.tap(TERMINAL)
    await run(phone, 'echo $KEPT > kept.txt')
    await fileSays(file('kept.txt'), 'heron')
  },
}

async function useTheKeys(phone, file) {
  phone.step('the arrow brings the last command back')
  await run(phone, 'echo twice >> twice.txt')
  await fileSays(file('twice.txt'), 'twice')
  await phone.tap(id('up'))
  await phone.press('return')
  await fileSays(file('twice.txt'), 'twice\ntwice')
  phone.step('a sign, and control with a letter')
  await phone.type('echo piped ')
  await phone.tap(id('|'))
  await run(phone, ' cat > piped.txt')
  await fileSays(file('piped.txt'), 'piped')
  await run(phone, 'cat')
  await phone.tap(id('control'))
  await phone.type('c')
  await run(phone, 'echo free > free.txt')
  await fileSays(file('free.txt'), 'free')
}
