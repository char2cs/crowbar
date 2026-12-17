'use client'

import * as React from 'react'

import { formatCodeBlock, isLangSupported } from '@platejs/code-block'
import { BracketsCurlyIcon } from '@phosphor-icons/react'
import { type TCodeBlockElement, NodeApi } from 'platejs'
import { type PlateElementProps, PlateElement } from 'platejs/react'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { CODE_SYNTAX_THEME } from '@/components/ui/code-syntax-theme'
import { useRedecorateWhenGrammarReady } from '@/components/editor/plugins/use-redecorate-when-grammar-ready'

import { MermaidCodeBlock } from '@/features/editor/markdown/plate/mermaid-code-block'

import { CodeBlockCombobox } from './code-block-combobox'
import { CopyButton } from './copy-button'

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
