import { SPACES, THREADS } from '../computer/household.mjs'
import { row } from '../driver/target.mjs'
import { assertEqual } from '../../lib/wait.mjs'
import { WELCOME, connectByLink, openSpace } from '../moves/connect.mjs'

export default {
  name: 'connect',
  async run(scene) {
    const { phone, computer } = scene
    await phone.launch()
    await phone.see(WELCOME)
    await phone.see('Connect your computer')
    await connectByLink(scene, await computer.link())
    await openSpace(scene, SPACES[0])
    await phone.see(row(THREADS.resting))
    const devices = await computer.devices()
    assertEqual(devices.length, 1, 'the computer lists this one device')
  },
}
