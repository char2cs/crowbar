import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker'
import CssWorker from 'monaco-editor/esm/vs/language/css/css.worker?worker'
import HtmlWorker from 'monaco-editor/esm/vs/language/html/html.worker?worker'
import JsonWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker'

const JSON_LABELS = ['json']
const CSS_LABELS = ['css', 'scss', 'less']
const HTML_LABELS = ['html', 'handlebars', 'razor']

declare global {
  interface Window {
    MonacoEnvironment?: {
      getWorker: (_workerId: string, label: string) => Worker
    }
  }
}

type MonacoEnvironmentHost = Pick<Window, 'MonacoEnvironment'>

function createWorker(label: string): Worker {
  if (JSON_LABELS.includes(label)) return new JsonWorker()
  if (CSS_LABELS.includes(label)) return new CssWorker()
  if (HTML_LABELS.includes(label)) return new HtmlWorker()
  return new EditorWorker()
}

function installMonacoEnvironment(host: MonacoEnvironmentHost): void {
  host.MonacoEnvironment = {
    getWorker: (_workerId, label) => createWorker(label),
  }
}

if (typeof window !== 'undefined') installMonacoEnvironment(window)
