// Run with make codex-plugin-check. Use the real Codex client, but never start a model turn.
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { delimiter, join } from 'node:path'
import { createInterface } from 'node:readline'

const root = process.cwd()
const scratch = mkdtempSync(join(tmpdir(), 'tusk-codex-'))
const cwd = join(scratch, 'vault')
const env = {
  ...process.env,
  CODEX_HOME: join(scratch, 'codex'),
  PATH: join(root, 'bin') + delimiter + process.env.PATH,
}
delete env.TUSK_WORKSPACE

try {
  mkdirSync(env.CODEX_HOME)
  mkdirSync(cwd)
  writeFileSync(join(cwd, 'fixture.md'), '# Plugin fixture\n')
  const run = (command, ...args) => execFileSync(command, args, { cwd, env, stdio: 'inherit' })
  run('tusk', 'init', '--name', 'plugin-check')
  run('tusk', 'reindex')
  run('codex', 'plugin', 'marketplace', 'add', root)
  run('codex', 'plugin', 'add', 'tusk@tusk')
  await checkPlugin()
  console.log('Codex loaded the vault skill and queried and updated a Tusk note.')
} finally {
  rmSync(scratch, { recursive: true, force: true })
}

async function checkPlugin() {
  const app = spawn('codex', ['app-server'], { cwd, env, stdio: ['pipe', 'pipe', 'inherit'], timeout: 30000 })
  const closed = new Promise(resolve => app.once('close', resolve))
  const replies = createInterface({ input: app.stdout })[Symbol.asyncIterator]()
  let sequence = 0

  // Requests are sequential. Skip asynchronous notifications between replies.
  async function request(method, params) {
    const id = ++sequence
    app.stdin.write(JSON.stringify({ id, method, params }) + '\n')
    for (;;) {
      const { value, done } = await replies.next()
      assert(!done, `Codex stopped during ${method}`)
      const reply = JSON.parse(value)
      if (reply.id !== id) continue
      assert(!reply.error, JSON.stringify(reply.error))
      return reply.result
    }
  }

  try {
    await request('initialize', {
      clientInfo: { name: 'tusk-check', version: '1' },
      capabilities: { experimentalApi: true },
    })
    app.stdin.write('{"method":"initialized"}\n')
    const { data } = await request('skills/list', {})
    assert(data.flatMap(row => row.skills).some(skill =>
      skill.pluginId === 'tusk@tusk' && skill.enabled && skill.name === 'tusk:vault'))

    // A local provider avoids preconnecting to a hosted model.
    const { thread } = await request('thread/start', { cwd, ephemeral: true, modelProvider: 'ollama' })
    const threadId = thread.id
    const status = await request('mcpServerStatus/list', { threadId, serverName: 'tusk' })
    assert.equal(status.data[0]?.pluginId, 'tusk@tusk')

    const call = async (tool, args) => {
      const result = await request('mcpServer/tool/call', { threadId, server: 'tusk', tool, arguments: args })
      assert(!result.isError, JSON.stringify(result.content))
      return result.content[0].text
    }
    const { results } = JSON.parse(await call('tusk_query', { filter: 'type=note' }))
    assert.deepEqual(results.map(row => row.id), ['fixture'])
    await call('tusk_node_modify', { id: 'fixture', body: '# Updated fixture\n' })
    assert.match(readFileSync(join(cwd, 'fixture.md'), 'utf8'), /^# Updated fixture$/m)
  } finally {
    app.stdin.end()
    await closed
  }
}
