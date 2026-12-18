'use client'

import * as React from 'react'

import { formatCodeBlock, isLangSupported } from '@platejs/code-block'
import { BracketsCurlyIcon } from '@phosphor-icons/react'
import { type TCodeBlockElement, NodeApi } from 'platejs'
import { type PlateElementProps, PlateElement } from 'platejs/react'

import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'
import { useRedecorateWhenGrammarReady } from '@/components/editor/plugins/code-block/use-redecorate-when-grammar-ready'

import { MermaidCodeBlock } from '@/features/editor/markdown/plate/mermaid/mermaid-code-block'

import { CodeBlockCombobox } from './code-block-combobox'
import { CopyButton } from '../button/copy-button'

export const CODE_SYNTAX_THEME = String.raw`**:[.hljs-addition]:bg-[#f0fff4] **:[.hljs-addition]:text-[#22863a] dark:**:[.hljs-addition]:bg-[#3c5743] dark:**:[.hljs-addition]:text-[#ceead5] **:[.hljs-attr,.hljs-attribute,.hljs-literal,.hljs-meta,.hljs-number,.hljs-operator,.hljs-selector-attr,.hljs-selector-class,.hljs-selector-id,.hljs-variable]:text-[#005cc5] dark:**:[.hljs-attr,.hljs-attribute,.hljs-literal,.hljs-meta,.hljs-number,.hljs-operator,.hljs-selector-attr,.hljs-selector-class,.hljs-selector-id,.hljs-variable]:text-[#6596cf] **:[.hljs-built\\\\_in,.hljs-symbol]:text-[#e36209] dark:**:[.hljs-built\\\\_in,.hljs-symbol]:text-[#c3854e] **:[.hljs-bullet]:text-[#735c0f] **:[.hljs-comment,.hljs-code,.hljs-formula]:text-[#6a737d] dark:**:[.hljs-comment,.hljs-code,.hljs-formula]:text-[#6a737d] **:[.hljs-deletion]:bg-[#ffeef0] **:[.hljs-deletion]:text-[#b31d28] dark:**:[.hljs-deletion]:bg-[#473235] dark:**:[.hljs-deletion]:text-[#e7c7cb] **:[.hljs-emphasis]:italic **:[.hljs-keyword,.hljs-doctag,.hljs-template-tag,.hljs-template-variable,.hljs-type,.hljs-variable.language\\\\_]:text-[#d73a49] dark:**:[.hljs-keyword,.hljs-doctag,.hljs-template-tag,.hljs-template-variable,.hljs-type,.hljs-variable.language\\\\_]:text-[#ee6960] **:[.hljs-name,.hljs-quote,.hljs-selector-tag,.hljs-selector-pseudo]:text-[#22863a] dark:**:[.hljs-name,.hljs-quote,.hljs-selector-tag,.hljs-selector-pseudo]:text-[#36a84f] **:[.hljs-regexp,.hljs-string,.hljs-meta_.hljs-string]:text-[#032f62] dark:**:[.hljs-regexp,.hljs-string,.hljs-meta_.hljs-string]:text-[#3593ff] **:[.hljs-section]:font-bold **:[.hljs-section]:text-[#005cc5] dark:**:[.hljs-section]:text-[#61a5f2] **:[.hljs-strong]:font-bold **:[.hljs-title,.hljs-title.class\\\\_,.hljs-title.class\\\\_.inherited\\\\_\\\\_,.hljs-title.function\\\\_]:text-[#6f42c1] dark:**:[.hljs-title,.hljs-title.class\\\\_,.hljs-title.class\\\\_.inherited\\\\_\\\\_,.hljs-title.function\\\\_]:text-[#a77bfa]`

const MERMAID = 'mermaid'

type CodeBlockElementProps = PlateElementProps<TCodeBlockElement> & {
  showLanguageLabel?: boolean
}

function CodeBody({ children }: { children: React.ReactNode }) {
  return (
    <pre className="overflow-x-auto p-8 pr-4 font-mono text-sm leading-[normal] [tab-size:2] print:break-inside-avoid">
      <code>{children}</code>
    </pre>
  )
}

function CodeBlockActions({ element, editor, showLanguageLabel }: CodeBlockActionsProps) {
  return (
    <div className="absolute top-1 right-1 z-10 flex select-none gap-0.5" contentEditable={false}>
      {isLangSupported(element.lang) && (
        <Button
          size="icon"
          variant="ghost"
          className="size-6 text-xs"
          onClick={() => formatCodeBlock(editor, { element })}
          tooltip="Format code"
        >
          <BracketsCurlyIcon className="!size-3.5 text-muted-foreground" />
        </Button>
      )}

      <CodeBlockCombobox showLanguageLabel={showLanguageLabel} />

      <CopyButton
        size="icon"
        variant="ghost"
        className="size-6 gap-1 text-muted-foreground text-xs"
        value={() => NodeApi.string(element)}
      />
    </div>
  )
}

type CodeBlockActionsProps = Pick<CodeBlockElementProps, 'editor' | 'element'> & {
  showLanguageLabel: boolean
}

export function CodeBlockElement({ showLanguageLabel = true, ...props }: CodeBlockElementProps) {
  const { editor, element } = props
  const code = element.children.map((line) => NodeApi.string(line)).join('\n')
  const codeBody = <CodeBody>{props.children}</CodeBody>

  useRedecorateWhenGrammarReady(editor, element)

  return (
    <PlateElement className={cn('py-1', CODE_SYNTAX_THEME)} {...props}>
      <div className="relative rounded-md bg-muted/50">
        {element.lang === MERMAID ? (
          <MermaidCodeBlock code={code}>{codeBody}</MermaidCodeBlock>
        ) : (
          codeBody
        )}

        <CodeBlockActions editor={editor} element={element} showLanguageLabel={showLanguageLabel} />
      </div>
    </PlateElement>
  )
}
