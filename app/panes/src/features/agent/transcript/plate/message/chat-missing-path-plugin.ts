import { PathApi, type SlateEditor } from 'platejs'
import { createPlatePlugin } from 'platejs/react'

type NodeApi = SlateEditor['api']['node']

const skippingMissingPaths = (editor: SlateEditor, node: NodeApi): NodeApi =>
  ((at, options) => {
    if (PathApi.isPath(at) && !editor.api.hasPath(at)) return undefined
    return node(at, options)
  }) as NodeApi

export const ChatMissingPathPlugin = createPlatePlugin({ key: 'chat-missing-path' }).overrideEditor(
  ({ editor, api: { node } }) => ({ api: { node: skippingMissingPaths(editor, node) } }),
)
