import { MarkdownPlugin } from '@platejs/markdown'
import remarkGfm from 'remark-gfm'
import remarkMath from 'remark-math'

import 'katex/dist/katex.min.css'

import { BasicNodesKit } from '@/components/editor/plugins/basic/basic-nodes-kit'
import { BlockMenuKit } from '@/components/editor/plugins/block/block-menu-kit'
import { BlockPlaceholderKit } from '@/components/editor/plugins/block/block-placeholder-kit'
import { CalloutKit } from '@/components/editor/plugins/callout-kit'
import { CodeBlockKit } from '@/components/editor/plugins/code-block/code-block-kit'
import { FloatingToolbarKit } from '@/components/editor/floating-toolbar-kit'
import { LinkKit } from '@/components/editor/link-kit'
import { ListKit } from '@/components/editor/plugins/basic/list-kit'
import { MathKit } from '@/components/editor/plugins/math-kit'
import { SlashKit } from '@/components/editor/plugins/block/slash-kit'
import { TableKit } from '@/components/editor/plugins/table-kit'
import { TypographicLigaturePlugin } from '@/components/editor/plugins/basic/typographic-ligature-kit'
import { HtmlKit } from '../asset/html-node'
import { calloutMarkdownRules } from './markdown-callout-rules'
import { htmlMarkdownRules, pasteAsWritten } from './html/markdown-html-rules'
import { softBreakMarkdownRules } from './markdown-softbreak-rules'
import { MarkdownImageKit } from '../asset/markdown-image-node'
import { markMarkdownRules, remarkHtmlMarks } from './html/markdown-mark-rules'
import { remarkListItemBlocks, remarkListItemImages } from './markdown-list-rules'
import { tableMarkdownRules } from './markdown-table-rules'

function remarkGfmCompactTables(this: ThisParameterType<typeof remarkGfm>) {
  remarkGfm.call(this, { tablePipeAlign: false })
}

export const markdownPlugins = [
  ...BasicNodesKit,
  ...ListKit,
  ...TableKit,
  ...CodeBlockKit,
  ...LinkKit,
  ...MathKit,
  ...CalloutKit,
  ...HtmlKit,
  ...MarkdownImageKit,
  ...SlashKit,
  ...BlockMenuKit,
  ...FloatingToolbarKit,
  ...BlockPlaceholderKit,
  TypographicLigaturePlugin,
  MarkdownPlugin.configure({
    options: {
      remarkPlugins: [
        remarkGfmCompactTables,
        remarkMath,
        remarkHtmlMarks,
        remarkListItemImages,
        remarkListItemBlocks,
      ],
      remarkStringifyOptions: { emphasis: '*', bullet: '-', rule: '-' },
      rules: {
        ...calloutMarkdownRules,
        ...htmlMarkdownRules,
        ...markMarkdownRules,
        ...softBreakMarkdownRules,
        ...tableMarkdownRules,
      },
    },
  }).extend(pasteAsWritten),
]
