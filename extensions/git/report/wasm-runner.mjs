import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { WASI } from "node:wasi";

const [tmpDir, binary, ...args] = process.argv.slice(2);
const wasi = new WASI({
  version: "preview1",
  args: [binary, ...args],
  env: { ...process.env, TMPDIR: "/tmp" },
  preopens: { "/tmp": tmpDir, "/ext": fileURLToPath(new URL("..", import.meta.url)) },
  returnOnExit: true,
});
const module = await WebAssembly.compile(await readFile(binary));
const imports = { wasi_snapshot_preview1: wasi.wasiImport };
for (const { module: name, name: member, kind } of WebAssembly.Module.imports(module)) {
  if (name === "wasi_snapshot_preview1" || kind !== "function") continue;
  imports[name] ??= {};
  imports[name][member] = () => {
    throw new Error(`host import ${name}.${member} is not available in the test runner`);
  };
}
const instance = await WebAssembly.instantiate(module, imports);
process.exitCode = wasi.start(instance);
