import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const cli = process.env.RECORDER_CLI || fileURLToPath(new URL('record.mjs', import.meta.url))

test('rejects invalid requests before running a command', () => {
  for (const args of [[], ['bad.jpg'], ['--before', '.', 'a.gif'], ['--after', '.', 'a.gif'],
    ['--before', '.', '--after', '.', 'a.gif'], ['--cols', '1', 'a.gif'], ['--theme', 'x', 'a.gif'],
    ['--speed', 'NaN', 'a.gif'], ['x.gif', 'y.gif']]) {
    const result = spawnSync(process.execPath, [cli, ...args, '--', 'echo', 'hello'])
    assert.equal(result.status, 1)
    assert.match(String(result.stderr), /Usage:|distinct/)
  }
})

test('records two real terminals once each and preserves command arguments', t => {
  const cwd = mkdtempSync(join(tmpdir(), 'compare-'))
  t.after(() => rmSync(cwd, { recursive: true, force: true }))
  for (const name of ['before', 'after']) {
    mkdirSync(join(cwd, name))
    writeFileSync(join(cwd, name, 'demo.cjs'), [
      'if (process.env.PWD !== process.cwd()) process.exit(3)',
      'if (!process.stdout.isTTY || process.stdout.columns !== 40) process.exit(1)',
      'require("fs").appendFileSync("runs", JSON.stringify(process.argv.slice(2)))',
      'console.log("' + name + '")',
      'setTimeout(() => console.log("done"), 150)',
    ].join('\n'))
  }
  const args = ['two words', '--', '$HOME']
  execFileSync(process.execPath, [cli, '--before', 'before', '--after', 'after', '--cols', '40',
    'demo.gif', '--', 'node', 'demo.cjs', ...args], { cwd })
  for (const name of ['before', 'after']) {
    assert.equal(readFileSync(join(cwd, name, 'runs'), 'utf8'), JSON.stringify(args))
  }
  const gif = readFileSync(join(cwd, 'demo.gif'))
  assert.equal(gif.toString('ascii', 0, 6), 'GIF89a')
  assert.ok(gif.includes('NETSCAPE2.0'))
  assert.ok(gif.readUInt16LE(8) < 500, 'crop unused terminal rows')
})

test('a failed command leaves the previous PNG intact', t => {
  const cwd = mkdtempSync(join(tmpdir(), 'still-'))
  t.after(() => rmSync(cwd, { recursive: true, force: true }))
  const args = [cli, '--theme', 'light', 'sample.png', '--', 'node', '-e']
  execFileSync(process.execPath, [...args, 'console.log("ready")'], { cwd })
  const png = readFileSync(join(cwd, 'sample.png'))
  assert.equal(png.toString('ascii', 1, 4), 'PNG')
  const result = spawnSync(process.execPath, [...args, 'console.log("oops"); process.exit(2)'], { cwd })
  assert.equal(result.status, 1)
  assert.match(String(result.stderr), /exit 2/)
  assert.deepEqual(readFileSync(join(cwd, 'sample.png')), png)
})
