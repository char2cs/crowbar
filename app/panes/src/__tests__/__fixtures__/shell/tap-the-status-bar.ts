import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const WHERE = '../mobile/crates/codeview/src/workspace/pane/page/frame/to_the_top.js'
const LEAD_TO_THE_TOP = readFileSync(resolve(process.cwd(), WHERE), 'utf8')

export function tapTheStatusBar(
  scroller: HTMLElement,
  scrollTo: (wanted: ScrollToOptions) => void,
): void {
  Object.assign(scroller, { scrollTo })
  Object.assign(document, { elementFromPoint: () => scroller })
  new Function(LEAD_TO_THE_TOP)()
  Reflect.deleteProperty(document, 'elementFromPoint')
}
