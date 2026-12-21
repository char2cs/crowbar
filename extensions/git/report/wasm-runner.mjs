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
const { instance } = await WebAssembly.instantiate(await readFile(binary), {
  wasi_snapshot_preview1: wasi.wasiImport,
});
process.exitCode = wasi.start(instance);
