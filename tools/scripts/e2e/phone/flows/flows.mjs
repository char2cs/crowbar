import connect from './arrive/connect.mjs'
import secondComputer from './arrive/second-computer.mjs'
import tabs from './code/tabs.mjs'
import terminal from './code/terminal.mjs'
import webTab from './code/web-tab.mjs'
import away from './endure/away.mjs'
import computerAway from './endure/computer-away.mjs'
import dialog from './endure/dialog.mjs'
import killed from './endure/killed.mjs'
import network from './endure/network.mjs'
import crowd from './fit/crowd.mjs'
import keyboard from './fit/keyboard.mjs'
import settings from './fit/settings.mjs'
import wear from './fit/wear.mjs'
import folders from './walk/folders.mjs'
import hold from './walk/hold.mjs'
import running from './walk/running.mjs'
import search from './walk/search.mjs'
import slidesOnWeb from './walk/slides-on-web.mjs'
import statusBar from './walk/status-bar.mjs'
import twoFingers from './walk/two-fingers.mjs'
import answerAgent from './write/answer-agent.mjs'
import newThread from './write/new-thread.mjs'
import readThread from './write/read-thread.mjs'
import typeAtOnce from './write/type-at-once.mjs'
import unsentThread from './write/unsent-thread.mjs'

export const FLOWS = [
  connect,
  secondComputer,
  readThread,
  folders,
  slidesOnWeb,
  statusBar,
  hold,
  twoFingers,
  running,
  search,
  newThread,
  unsentThread,
  typeAtOnce,
  answerAgent,
  terminal,
  tabs,
  webTab,
  away,
  killed,
  dialog,
  network,
  computerAway,
  keyboard,
  wear,
  settings,
  crowd,
]
