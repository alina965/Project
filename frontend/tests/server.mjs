import { spawn } from 'node:child_process'
import { mkdtempSync, copyFileSync, existsSync, readdirSync } from 'node:fs'
import { tmpdir, homedir } from 'node:os'
import { join, resolve } from 'node:path'

const root = resolve('..')
const dir = mkdtempSync(join(tmpdir(), 'smartfridge-e2e-'))
for (const name of ['catalog.json', 'recipes.json']) copyFileSync(join(root, 'data', name), join(dir, name))
let go = process.env.GO_EXECUTABLE || 'go'
if (!process.env.GO_EXECUTABLE && process.platform === 'win32') {
  const sdk = join(homedir(), 'sdk')
  if (existsSync(sdk)) {
    const local = readdirSync(sdk).filter(n => n.startsWith('go') && existsSync(join(sdk, n, 'bin', 'go.exe'))).sort().reverse()[0]
    if (local) go = join(sdk, local, 'bin', 'go.exe')
  }
}
// Build a direct child executable so stopping tests also stops the server on Windows.
const binary = join(dir, process.platform === 'win32' ? 'server.exe' : 'server')
const build = spawn(go, ['build', '-o', binary, './cmd/server'], { cwd: join(root, 'backend'), stdio: 'inherit', windowsHide: true })
build.on('error', e => { console.error(e); process.exit(1) })
build.on('exit', code => {
  if (code) process.exit(code)
  const server = spawn(binary, [], { cwd: root, stdio: 'inherit', windowsHide: true, env: { ...process.env, ADDR: '127.0.0.1:18080', DATA_DIR: dir } })
  server.on('error', e => { console.error(e); process.exit(1) })
  server.on('exit', code => process.exit(code || 0))
  for (const signal of ['SIGINT','SIGTERM']) process.on(signal, () => { server.kill(); process.exit(0) })
  process.on('exit', () => server.kill())
})
