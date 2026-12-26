'use client'

import { type CodeBlockConfig, CodeBlockRules } from '@platejs/code-block'
import { CodeBlockPlugin, CodeLinePlugin, CodeSyntaxPlugin } from '@platejs/code-block/react'

import { CodeBlockElement } from '@/components/ui/code-block/code-block-element'
import { CodeLineElement } from '@/components/ui/code-block/code-line-element'
import { CodeSyntaxLeaf } from '@/components/ui/code-leaf/code-syntax-leaf'
import { createShikiLowlight } from './shiki-lowlight'

export const CodeBlockKit = [
  CodeBlockPlugin.configure({
    inputRules: [CodeBlockRules.markdown({ on: 'match' })],
    node: { component: CodeBlockElement },
    options: {
      lowlight: createShikiLowlight() as unknown as CodeBlockConfig['options']['lowlight'],
    },
    shortcuts: { toggle: { keys: 'mod+alt+8' } },
  }),
  CodeLinePlugin.withComponent(CodeLineElement),
  CodeSyntaxPlugin.withComponent(CodeSyntaxLeaf),
]
