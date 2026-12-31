import { watch } from 'node:fs'
import { readFile } from 'node:fs/promises'
import { dirname } from 'node:path'
import { Signal } from '../computer/signal.mjs'
import { KEYBOARD, id } from '../driver/target.mjs'

const RETURN = 'return'
export const TERMINAL = id('terminal')

export async function openCode(phone) {
  await phone.tap(id('open-code-thread'))
  await phone.see(id('title-code'))
}

export async function openTerminal(phone) {
  await phone.tap(id('open terminal'))
  await phone.see(TERMINAL)
  await phone.tap(TERMINAL)
  await phone.see(KEYBOARD)
}

export async function run(phone, command) {
  await phone.type(command)
  await phone.press(RETURN)
}

export async function fileSays(path, text) {
  const changes = new Signal()
  const eye = watch(dirname(path), () => changes.ring())
  const isWritten = async () => (await readFile(path, 'utf8')).trim() === text
  try {
    await changes.until(`write “${text}” to ${path}`, isWritten)
  } finally {
    eye.close()
  }
}
