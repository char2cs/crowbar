import { chmodSync, mkdirSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'

export const STUB_PROVIDER_ID = 'e2estub'

export const STUB_BIN_NAME = 'e2e-stub-provider'

const TOOL_KINDS =
  '{ Read: read, Edit: edit, Write: edit, Bash: execute, Grep: search, Glob: search, WebFetch: fetch }'

function descriptor(bin) {
  return `id: ${STUB_PROVIDER_ID}
display_name: E2E Stub
spawn:
  cmd: "${bin}"
  interactive_required: true
events:
  session_start:
    in: session_start
    map:
      session_id: session_id
  user_prompt:
    in: user_prompt
    map:
      message: prompt
      scope_id: agent_id
  turn_stop:
    in: turn_stop
    map:
      session_id: session_id
      message: last_assistant_message
  turn_failed:
    in: turn_failed
    map:
      session_id: session_id
      reason: reason
  message_delta:
    in: message_delta
    map:
      session_id: session_id
      turn_id: turn_id
      message_id: message_id
      index: index
      final: final
      text: delta
  reasoning_delta:
    in: reasoning_delta
    map:
      session_id: session_id
      turn_id: turn_id
      message_id: message_id
      index: index
      final: final
      text: delta
  tool_pre:
    kind_map: ${TOOL_KINDS}
    in: tool_pre
    map:
      session_id: session_id
      tool_id: tool_use_id
      tool_name: tool_name
      tool_kind: tool_name
      tool_target: { first_present: [tool_input.file_path, tool_input.command, tool_input.pattern, tool_input.url] }
      scope_id: agent_id
  tool_post:
    kind_map: ${TOOL_KINDS}
    in: tool_post
    map:
      session_id: session_id
      tool_id: tool_use_id
      tool_name: tool_name
      tool_kind: tool_name
      tool_target: { first_present: [tool_input.file_path, tool_input.command, tool_input.pattern, tool_input.url] }
      scope_id: agent_id
  permission:
    ask: permission
    timeout_seconds: 86340
    map:
      session_id: session_id
      prompt_id: prompt_id
      message: tool_name
      tool_name: tool_name
      tool_target: tool_input.command
      tool_input: tool_input
    reply:
      allow: '{"decision":{"behavior":"allow"}}'
      deny: '{"decision":{"behavior":"deny","message":{reason_json}}}'
injected_prompts:
  - kind: task_notification
    needle: "<task-notification>"
hooks_injection:
  - set_env:
      name: STUB_HOOK
      value: "{hook_curl} {hook_url}"
  - write_file:
      path: "{crowbar_home}/e2e-tokens/{segid}"
      content: "{runner_token}"
runtime:
  transport: hooks
  hooks:
    format: json
mcp_wire:
  kind: json_file
  file: mcp.json
  flag: --mcp-config
  transport: http
session:
  resume: { arg: "--resume {id}" }
  persists: turn_start
model:
  available: [sonnet, opus]
  strategy: restart_tui
  apply:
    - pass_arg: { arg: "--model", value: "{model}" }
effort:
  available:
    "*": [low, high]
  strategy: restart_tui
  apply:
    - pass_arg: { arg: "--effort", value: "{effort}" }
presentation:
  prompt_submit:
    strategy: restart_tui
    fresh:
      - pass_arg: { positional: "--" }
      - pass_arg: { positional: "{message}" }
    resume:
      - pass_arg: { positional: "--" }
      - pass_arg: { positional: "{message}" }
`
}

export const typedFile = (home) => join(home, 'e2e-typed')

export function stubProviderFiles(home, runDir) {
  const bin = join(runDir, 'bin', STUB_BIN_NAME)
  return {
    program: { path: bin, text: `#!/bin/sh\necho ready\nexec tee -a '${typedFile(home)}'\n` },
    description: {
      path: join(home, 'descriptors', `${STUB_PROVIDER_ID}.yaml`),
      text: descriptor(bin),
    },
  }
}

export function installStubProvider(home, runDir) {
  const { program, description } = stubProviderFiles(home, runDir)
  for (const { path, text } of [program, description]) {
    mkdirSync(dirname(path), { recursive: true })
    writeFileSync(path, text)
  }
  chmodSync(program.path, 0o755)
  return program.path
}
