package double

import "strings"

const ValidScenario = `id: UF-THR-03
surfaces: [api, cli, shell, pane]
variants: [steady, engine-kill9-step-3, provider-hang, shell-restart]
given:
  - space: main
  - repo: {commits: 2, origin: true}
  - provider: scripts/claude.yaml
when:
  - key: mod+n
  - type: hello
  - post: {action: thread.send, args: {text: hi}}
  - get: {action: thread.get}
  - cli: {args: [ext, install, pkg.crowbar-ext]}
  - wait-for: {event: turn.finished, deadline: 30s}
  - clock.advance: 5s
  - fault: {kind: kill9, on: tool.started}
  - pane.query: {label: Chat}
  - pane.eval: {label: Chat, script: "1"}
then:
  - stream: turn.finished
  - file: {path: README.md, contains: hello}
  - get: {action: thread.get, expect: {state: idle}}
  - cli: {args: [pair], exit: 0}
  - pane.query: {label: Chat, expect: done}
`

func ReplaceOnce(
	text string,
	from string,
	to string,
) string {
	return strings.Replace(text, from, to, 1)
}
