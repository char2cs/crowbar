import { MarkdownPlugin } from '@platejs/markdown'
import { type CodeBlockConfig, CodeBlockRules } from '@platejs/code-block'
import { CodeBlockPlugin, CodeLinePlugin, CodeSyntaxPlugin } from '@platejs/code-block/react'
import remarkGfm from 'remark-gfm'

import { BasicNodesKit } from '@/components/editor/plugins/basic/basic-nodes-kit'
import { CalloutKit } from '@/components/editor/plugins/callout-kit'
import { IndentPlugin } from '@platejs/indent/react'
import { ListKit, ListPluginStatic } from '@/components/editor/plugins/basic/list-kit'
import { ParagraphPlugin } from 'platejs/react'
import { ParagraphElement } from '@/components/ui/text-node/paragraph-element'
import {
  ChatLinkKit,
  ChatLinkKitStatic,
} from '@/features/agent/composer/plate/attachments/link/chat-link-kit'
import { LinkPlugin } from '@platejs/link/react'
import { CalloutKitStatic } from '@/components/editor/plugins/callout-kit-static'
import { CalloutPlugin } from '@platejs/callout/react'
import {
  TableCellHeaderPlugin,
  TableCellPlugin,
  TablePlugin,
  TableRowPlugin,
} from '@platejs/table/react'
import { MarkFloatingToolbarKit } from '@/components/editor/mark-floating-toolbar-kit'
import { HtmlKit } from '@/features/editor/markdown/asset/html-node'
import { MarkdownImageKit } from '@/features/editor/markdown/asset/markdown-image-node'
import { calloutMarkdownRules } from '@/features/editor/markdown/rule/markdown-callout-rules'
import {
  htmlMarkdownRules,
  pasteAsWritten,
} from '@/features/editor/markdown/rule/html/markdown-html-rules'
import {
  markMarkdownRules,
  remarkHtmlMarks,
} from '@/features/editor/markdown/rule/html/markdown-mark-rules'
import { remarkListItemBlocks } from '@/features/editor/markdown/rule/markdown-list-rules'
import { tableMarkdownRules } from '@/features/editor/markdown/rule/markdown-table-rules'
import { ChatFreshTextPlugin } from '@/features/agent/transcript/plate/chat-fresh-text-plugin'
import { LongWordPlugin } from '@/features/agent/transcript/plate/long-word-plugin'
import { ChatMissingPathPlugin } from '@/features/agent/transcript/plate/message/chat-missing-path-plugin'
import { TypographicLigaturePlugin } from '@/components/editor/plugins/basic/typographic-ligature-kit'
import { createShikiLowlight } from '@/components/editor/plugins/code-block/shiki-lowlight'
import { CodeSyntaxLeaf } from '@/components/ui/code-leaf/code-syntax-leaf'
import { CodeSyntaxLeafStatic } from '@/components/ui/code-leaf/code-syntax-leaf-static'
import { CodeLeafStatic } from '@/components/ui/code-leaf/code-leaf-static'
import { CodePlugin } from '@platejs/basic-nodes/react'
import { CommentCodeLineElement } from '@/features/editor/markdown/comment/comment-code-line-element'
import { CommentTableCellElement } from '@/features/editor/markdown/comment/comment-table-cell-element'
import { CommentTableCellHeaderElement } from '@/features/editor/markdown/comment/comment-table-cell-header-element'
import { CommentTableElement } from '@/features/editor/markdown/comment/comment-table-element'
import { CommentTableRowElement } from '@/features/editor/markdown/comment/comment-table-row-element'
import { ChatCodeBlockElement } from '@/features/agent/composer/plate/attachments/code/chat-code-block-element'
import { ChatCodeBlockElementStatic } from '@/features/agent/composer/plate/attachments/code/chat-code-block-element-static'
import { ChatMarkdownImageElement } from '@/features/agent/composer/plate/attachments/image/chat-markdown-image-element'
import { ChatMarkdownImageElementStatic } from '@/features/agent/composer/plate/attachments/image/chat-markdown-image-element-static'
import { ChatParagraphElement } from '@/features/agent/composer/plate/attachments/chat-paragraph-element'

const CHAT_CODE_BLOCK_CONFIG = {
  inputRules: [CodeBlockRules.markdown({ on: 'match' })],
  options: { lowlight: createShikiLowlight() as unknown as CodeBlockConfig['options']['lowlight'] },
  shortcuts: { toggle: { keys: 'mod+alt+8' } },
}

const ChatCodeBlockPlugin = CodeBlockPlugin.configure({
  ...CHAT_CODE_BLOCK_CONFIG,
  node: { component: ChatCodeBlockElement },
})

const ChatCodeBlockPluginStatic = CodeBlockPlugin.configure({
  ...CHAT_CODE_BLOCK_CONFIG,
  node: { component: ChatCodeBlockElementStatic },
})

const ChatMarkdownImageKit = [
  MarkdownImageKit[0].configure({ node: { component: ChatMarkdownImageElement } }),
]

export const CHAT_REMARK_PLUGINS = [remarkGfm, remarkHtmlMarks, remarkListItemBlocks]

export const chatComposerPlugins = [
  ...BasicNodesKit,
  ...ListKit,
  IndentPlugin.configure({ options: { offset: 16 } }),
  ...ChatLinkKit,
  ...HtmlKit,
  ...CalloutKit,
  ...ChatMarkdownImageKit,
  TablePlugin.withComponent(CommentTableElement),
  TableRowPlugin.withComponent(CommentTableRowElement),
  TableCellPlugin.withComponent(CommentTableCellElement),
  TableCellHeaderPlugin.withComponent(CommentTableCellHeaderElement),
  ChatCodeBlockPlugin,
  CodeLinePlugin.withComponent(CommentCodeLineElement),
  CodeSyntaxPlugin.withComponent(CodeSyntaxLeaf),
  ParagraphPlugin.withComponent(ChatParagraphElement),
  ...MarkFloatingToolbarKit,
  ChatFreshTextPlugin,
  LongWordPlugin,
  ChatMissingPathPlugin,
  TypographicLigaturePlugin,
  MarkdownPlugin.configure({
    options: {
      remarkPlugins: CHAT_REMARK_PLUGINS,
      remarkStringifyOptions: { emphasis: '*', bullet: '-' },
      rules: {
        ...calloutMarkdownRules,
        ...htmlMarkdownRules,
        ...markMarkdownRules,
        ...tableMarkdownRules,
      },
    },
  }).extend(pasteAsWritten),
]

const STATIC_NODE_OVERRIDES: Record<string, (typeof chatComposerPlugins)[number]> = {
  [LinkPlugin.key]: ChatLinkKitStatic[0],
  [ListPluginStatic.key]: ListPluginStatic,
  [CalloutPlugin.key]: CalloutKitStatic[0],
  [CodeBlockPlugin.key]: ChatCodeBlockPluginStatic,
  [CodeSyntaxPlugin.key]: CodeSyntaxPlugin.withComponent(CodeSyntaxLeafStatic),
  [CodePlugin.key]: CodePlugin.withComponent(CodeLeafStatic),
  [ParagraphPlugin.key]: ParagraphPlugin.withComponent(ParagraphElement),
  [MarkdownImageKit[0].key]: MarkdownImageKit[0].configure({
    node: { component: ChatMarkdownImageElementStatic },
  }),
}

const STATIC_EXCLUDED_KEYS: readonly string[] = MarkFloatingToolbarKit.map((plugin) => plugin.key)

export const chatComposerPluginsStatic = chatComposerPlugins.flatMap((plugin) =>
  STATIC_EXCLUDED_KEYS.includes(plugin.key) ? [] : [STATIC_NODE_OVERRIDES[plugin.key] ?? plugin],
)
