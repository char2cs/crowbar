# Flows

## Scenario references

A scenario value may hold `${name}`; it is resolved per run before a step executes.

| Reference | Value |
| --- | --- |
| `workdir` | the run's working directory |
| `space.<name>.path`, `space.<name>.id` | a declared space |
| `repo.<name>.path` | a declared repo |
| `host.<name>.url`, `host.<name>.code` | a declared host |
| `fixture.<path>` | a file under the flows testdata |
| `port.<name>` | a free loopback TCP port reserved for the run |
| a capture name | a value captured by an earlier step |

`port.<name>` is reserved once when the run starts and is the same in every step of that run. Variants of one scenario running at once each reserve their own, so none share a fixed port.

## Per-variant expectations

A `post`, `get`, `get-until` or `then` `get` expectation may carry overrides under the reserved key `variants`, keyed by variant name. The override replaces the matching keys of `expect` in that variant only. A name the scenario does not list in its header is rejected.

```yaml
expect: {status: 409, variants: {engine-kill9-tool-started: {status: 200}}}
```
