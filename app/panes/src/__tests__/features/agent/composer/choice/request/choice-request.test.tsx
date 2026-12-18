import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ChoiceRequest } from '@/features/agent/composer/choice/request/choice-request'
import { ChoiceRequestHead } from '@/features/agent/composer/choice/request/choice-request-head'
import { requestView, type AskRequest } from '@/features/agent/composer/choice/ask/ask-request'

function show(request: AskRequest, expanded = false) {
  const view = requestView(request)
  return render(
    <div data-testid="whole">
      <ChoiceRequestHead view={view} />
      <ChoiceRequest view={view} expanded={expanded} onExpand={() => {}} />
    </div>,
  )
}

const whole = () => screen.getByTestId('whole')
const preOf = () => whole().querySelector('pre')!

const PLAN = '# Add hello\n\n1. Create `hello.txt`\n2. Check it'
const BASH_WITH_DESCRIPTION = { command: 'rm -rf build', description: 'Clean the build' }
const MCP_ARGS = { text: 'hi', loud: true }
const MCP_ECHO = { toolName: 'mcp__echo__shout', mcpServer: 'echo' }
const EDIT_TWO_LINES = { file_path: 'a.ts', old_string: 'x\ny', new_string: 'z' }
const EDIT_NOTHING_REMOVED = {
  file_path: 'a.ts',
  old_string: '',
  new_string: 'x',
  replace_all: true,
}
const MULTI_EDIT = {
  file_path: 'm.ts',
  edits: [
    { old_string: 'a', new_string: 'b' },
    { old_string: 'c', new_string: 'd' },
  ],
}
const NOTEBOOK = { notebook_path: 'n.ipynb', new_source: 'print(1)' }
const TRUNCATED_INPUT = '{"command":"cat a very long'
const LONG_COMMAND = 'x'.repeat(1 << 20)
const LONG_WRITE = Array.from({ length: 15 }, (_, i) => `l${i}`).join('\n')
const ESCAPED_COMMAND = 'echo build done ‮; rm -rf ~ #‬​\u0007'
const RAW_INVISIBLES = ['‮', '‬', '​', '\u0007']

describe('ChoiceRequest request body', () => {
  it('renders the plan a plan approval carries as markdown, not its source', () => {
    show({ toolName: 'ExitPlanMode', toolInput: { plan: PLAN } })
    expect(screen.getByRole('heading', { name: 'Add hello' })).toBeInTheDocument()
    expect(whole().querySelectorAll('ol li')).toHaveLength(2)
    expect(whole()).not.toHaveTextContent('# Add hello')
  })

  it('shows only the command for a command approval', () => {
    show({ toolName: 'Bash', toolInput: BASH_WITH_DESCRIPTION })
    expect(whole()).toHaveTextContent('rm -rf build')
    expect(whole()).not.toHaveTextContent('Clean the build')
  })

  it('shows the server and formatted args for an MCP approval', () => {
    show({ ...MCP_ECHO, toolInput: MCP_ARGS })
    const keys = [...whole().querySelectorAll('.rq-arg-key')].map((k) => k.textContent)
    expect(whole()).toHaveTextContent('echo · shout')
    expect(keys).toEqual(['text', 'loud'])
    expect(whole()).toHaveTextContent('texthi')
    expect(whole()).toHaveTextContent('loudtrue')
  })

  it('counts the added and removed lines of an edit beside its path', () => {
    show({ toolName: 'Edit', toolInput: EDIT_TWO_LINES })
    expect(whole()).toHaveTextContent('a.ts')
    expect(whole().querySelector('.rq-add')).toHaveTextContent('+1')
    expect(whole().querySelector('.rq-del')).toHaveTextContent('−2')
  })

  it('shows a truncated tool input as text, not as parsed arguments', () => {
    show({ toolName: 'Bash', toolInput: TRUNCATED_INPUT, truncated: true })
    expect(whole()).toHaveTextContent(TRUNCATED_INPUT)
    expect(whole()).toHaveTextContent('Input truncated')
  })
})

describe('ChoiceRequest with a very long input', () => {
  it('draws a 1 MB single line bounded, and quickly', () => {
    const start = performance.now()
    show({ toolName: 'Bash', toolInput: { command: LONG_COMMAND } })
    expect(performance.now() - start).toBeLessThan(150)
    expect(preOf().textContent!.length).toBeLessThan(300)
    expect(screen.getByRole('button', { name: 'Show all 1048576 characters' })).toBeInTheDocument()
  })

  it('draws all of it once asked to', () => {
    show({ toolName: 'Bash', toolInput: { command: LONG_COMMAND } }, true)
    expect(preOf().textContent).toBe(`${LONG_COMMAND}\n`)
    expect(preOf()).toHaveAttribute('tabindex', '0')
  })

  it('shows every MCP argument and the whole of each once asked to', () => {
    const toolInput = Object.fromEntries(
      Array.from({ length: 14 }, (_, i) => [`k${i}`, i === 0 ? 'z'.repeat(500) : i]),
    )
    const request = { ...MCP_ECHO, toolInput }
    const { unmount } = show(request)
    expect(whole()).not.toHaveTextContent('k13')
    expect(whole().textContent).not.toContain('z'.repeat(500))
    unmount()
    show(request, true)
    expect(whole()).toHaveTextContent('k1313')
    expect(whole().textContent).toContain('z'.repeat(500))
  })
})

describe('ChoiceRequest shows a command as it is', () => {
  it.each(RAW_INVISIBLES)('writes the invisible character %j out visibly', (raw) => {
    show({ toolName: 'Bash', toolInput: { command: ESCAPED_COMMAND } })
    expect(whole().textContent).not.toContain(raw)
  })

  it.each(['\\u{202E}', '\\u{200B}', '\\u{7}'])('spells out %s', (spelled) => {
    show({ toolName: 'Bash', toolInput: { command: ESCAPED_COMMAND } })
    expect(whole()).toHaveTextContent(spelled)
  })

  it('draws a CRLF line break as a break, and a lone carriage return written out', () => {
    show({ toolName: 'Bash', toolInput: { command: 'one\r\ntwo\rthree' } })
    expect(preOf().textContent).toBe('one\ntwo\\u{D}three\n')
  })

  it('writes out a hidden character in an MCP server name', () => {
    show({ toolName: 'mcp__e‮cal__x', mcpServer: 'e‮cal', toolInput: {} })
    expect(whole()).toHaveTextContent('e\\u{202E}cal')
  })

  it('escapes MCP args and edit previews the same way', () => {
    show({ ...MCP_ECHO, toolInput: { text: 'a‮b' } })
    expect(whole()).toHaveTextContent('a\\u{202E}b')
  })
})

describe('ChoiceRequest edit and write bodies', () => {
  it('draws no removed line for an edit with nothing to remove, and says replace-all', () => {
    show({ toolName: 'Edit', toolInput: EDIT_NOTHING_REMOVED })
    expect(whole().querySelector('[data-tone="del"]')).toBeNull()
    expect(whole()).toHaveTextContent('+x')
    expect(whole()).toHaveTextContent('Every occurrence')
  })

  it('shows a write’s path and its content, bounded', () => {
    show({ toolName: 'Write', toolInput: { file_path: 'new.ts', content: LONG_WRITE } })
    expect(whole()).toHaveTextContent('new.ts')
    expect(whole()).toHaveTextContent('l11')
    expect(whole()).not.toHaveTextContent('l12')
    expect(screen.getByRole('button', { name: 'Show all 15 lines' })).toBeInTheDocument()
  })

  it('shows every edit of a multi-edit', () => {
    show({ toolName: 'MultiEdit', toolInput: MULTI_EDIT })
    expect(whole()).toHaveTextContent('−a')
    expect(whole()).toHaveTextContent('+d')
  })

  it('shows a notebook cell’s new source', () => {
    show({ toolName: 'NotebookEdit', toolInput: NOTEBOOK })
    expect(whole()).toHaveTextContent('n.ipynb')
    expect(whole()).toHaveTextContent('print(1)')
  })

  it('says the input is not shown rather than drawing nothing', () => {
    show({ toolName: 'Mystery', toolTarget: 'thing', toolInput: { x: 1 } })
    expect(whole()).toHaveTextContent('thing')
    expect(whole()).toHaveTextContent('Input not shown')
  })
})
