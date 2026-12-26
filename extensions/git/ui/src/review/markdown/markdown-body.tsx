import { CheckBox } from '@/review/control/check-box'
import { useMemo, type ReactNode } from 'react'
import type { InlineNode } from './inline-node'
import type { MarkdownBlock } from './markdown-block'
import { parseBlocks } from './parse-blocks'
import { parseInline } from './parse-inline'

interface MarkdownBodyProps {
  source: string
}

function renderInline(node: InlineNode, index: number): ReactNode {
  if (node.kind === 'code') return <code key={index}>{node.text}</code>
  if (node.kind === 'strong') return <strong key={index}>{node.text}</strong>
  if (node.kind === 'emphasis') return <em key={index}>{node.text}</em>
  if (node.kind === 'strike') return <del key={index}>{node.text}</del>
  if (node.kind === 'link') {
    return (
      <a key={index} href={node.href} rel="noreferrer noopener">
        {node.text}
      </a>
    )
  }
  return node.text
}

function Inline({ text }: { text: string }) {
  return <>{parseInline(text).map(renderInline)}</>
}

function ListBlock({ block }: { block: Extract<MarkdownBlock, { kind: 'list' }> }) {
  const Tag = block.ordered ? 'ol' : 'ul'
  return (
    <Tag>
      {block.items.map((item, index) => (
        <li key={index} className={item.checked === null ? undefined : 'rv-task'}>
          {item.checked !== null && <CheckBox checked={item.checked} readOnly />}
          <Inline text={item.text} />
        </li>
      ))}
    </Tag>
  )
}

function HeadingBlock({ level, text }: { level: number; text: string }) {
  const Tag = `h${level}` as 'h1'
  return (
    <Tag>
      <Inline text={text} />
    </Tag>
  )
}

function Block({ block }: { block: MarkdownBlock }) {
  if (block.kind === 'heading') return <HeadingBlock level={block.level} text={block.text} />
  if (block.kind === 'code') {
    return (
      <pre>
        <code>{block.text}</code>
      </pre>
    )
  }
  if (block.kind === 'quote') {
    return (
      <blockquote>
        <Inline text={block.text} />
      </blockquote>
    )
  }
  if (block.kind === 'list') return <ListBlock block={block} />
  if (block.kind === 'rule') return <hr />
  return (
    <p>
      <Inline text={block.text} />
    </p>
  )
}

export function MarkdownBody({ source }: MarkdownBodyProps) {
  const blocks = useMemo(() => parseBlocks(source), [source])
  return (
    <div className="rv-prose">
      {blocks.map((block, index) => (
        <Block key={index} block={block} />
      ))}
    </div>
  )
}
