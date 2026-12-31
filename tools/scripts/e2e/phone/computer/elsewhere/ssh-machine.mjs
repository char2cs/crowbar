import { createReadStream } from 'node:fs'
import { dirname } from 'node:path'
import { Readable } from 'node:stream'
import { tool } from '../../simulator/tool.mjs'
import { endsWithTheLine, hear, makeEar } from '../ear.mjs'

const HERE = '127.0.0.1'
const ALWAYS = ['-o', 'BatchMode=yes']
const OWN_LINE = ['-o', 'ControlPath=none', '-o', 'ExitOnForwardFailure=yes']
const WRITE = 'mkdir -p "$(dirname "$1")" && cat > "$1"'
const MAKE_ROOT = 'cd "$(mktemp -d)" && pwd -P'
const PROCESSORS = { arm64: 'arm64', aarch64: 'arm64', x86_64: 'amd64' }

const quoted = (word) => `'${String(word).replaceAll("'", `'\\''`)}'`
const said = (words) => words.map(quoted).join(' ')
const script = (text, ...args) => ['sh', '-c', text, 'sh', ...args]

export class SshMachine {
  constructor(host, socket) {
    this.host = host
    this.shared = ['-o', 'ControlMaster=auto', '-o', 'ControlPersist=yes', '-o']
    this.shared.push(`ControlPath=${socket}`)
    this.inside = (words) => ['ssh', ...ALWAYS, ...this.shared, host, said(words)]
  }

  run(words, options) {
    const [command, ...args] = this.inside(words)
    return tool(command, args, options)
  }

  whileConnected(ports, ...words) {
    const ways = ports.flatMap(([here, there]) => ['-L', `${HERE}:${here}:${HERE}:${there}`])
    return [...ALWAYS, ...OWN_LINE, ...ways, this.host, said(endsWithTheLine(...words))]
  }

  async makeRoot() {
    return (await this.run(script(MAKE_ROOT))).trim()
  }

  async platform() {
    const [system, processor] = (await this.run(['uname', '-sm'])).trim().split(' ')
    return { GOOS: system.toLowerCase(), GOARCH: PROCESSORS[processor] }
  }

  makeFolder(path) {
    return this.run(['mkdir', '-p', path])
  }

  write(path, text) {
    return this.run(script(WRITE, path), { give: Readable.from([text]) })
  }

  async install(path, file) {
    await this.run(script(WRITE, path), { give: createReadStream(file) })
    await this.allowToRun(path)
  }

  allowToRun(path) {
    return this.run(['chmod', '755', path])
  }

  read(path) {
    return this.run(['cat', path])
  }

  git(folder, ...args) {
    return this.run([
      'env',
      `GIT_CEILING_DIRECTORIES=${dirname(folder)}`,
      'git',
      '-C',
      folder,
      ...args,
    ])
  }

  makeEar(path) {
    return makeEar(this.inside, path)
  }

  hear(path) {
    return hear(this.inside, path)
  }

  remove(root) {
    return this.run(['rm', '-rf', root])
  }

  hangUp() {
    return tool('ssh', [...this.shared, '-O', 'exit', this.host])
  }
}
