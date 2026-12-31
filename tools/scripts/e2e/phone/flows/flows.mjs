import connect from './connect.mjs'
import newThread from './new-thread.mjs'
import readThread from './read-thread.mjs'

export const FLOWS = [connect, readThread, newThread]
