#!/usr/bin/env node
import { execFileSync } from 'node:child_process'
import { copyFileSync, mkdtempSync, realpathSync, rmSync, statSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { parseArgs } from 'node:util'
import { spawn } from 'node-pty'
import { chromium } from 'playwright-core'
import { encodeGIF, fps, prepareTerminal, themes } from './terminal.mjs'

const help = [
  'Usage: forj-record [options] output.gif|output.png -- command [args...]',
  '  --before DIR --after DIR   Run the same command once in each directory',
  '  --cols N                   Terminal width, 16 to 160 (default 80)',
  '  --theme dark|light         Default dark',
  '  --speed N                  Playback multiplier, 0.5 to 4 (default 1)',
  'Commands run with your environment and must finish within 30 seconds.',
].join('\n')

function options(args) {
  const split = args.indexOf('--')
  if (split < 1 || !args[split + 1]) throw Error(help)
  const string = { type: 'string' }
  const { values, positionals } = parseArgs({
    args: args.slice(0, split), allowPositionals: true,
    options: { before: string, after: string, cols: string, theme: string, speed: string },
  })
  const [file] = positionals
  if (positionals.length !== 1 || !/\.(gif|png)$/.test(file)) throw Error(help)
  if (!statSync(dirname(file)).isDirectory()) throw Error('Choose an existing output directory.')
  const { before, after, theme = 'dark' } = values
  const cols = Number(values.cols ?? 80)
  const speed = Number(values.speed ?? 1)
  if (!Object.hasOwn(themes, theme) || !Number.isInteger(cols) || cols < 16 || cols > 160 ||
      !(speed >= 0.5 && speed <= 4)) throw Error(help)
  const dirs = before === undefined && after === undefined ? [process.cwd()] : [before, after]
  if (!dirs.every(dir => dir && statSync(dir).isDirectory())) throw Error(help)
  // node-pty also exports cwd as PWD. Resolve relative paths before spawning.
  const roots = dirs.map(dir => realpathSync(dir))
  if (roots.length === 2 && roots[0] === roots[1]) {
    throw Error('Choose distinct before and after directories.')
  }
  return { file: resolve(file), dirs: roots, theme, cols, speed, command: args.slice(split + 1) }
}

async function capture(cwd, { command, cols, speed }) {
  const [bin, ...args] = command
  const child = spawn(bin, args, {
    cwd, cols, rows: 24, name: 'xterm-256color',
    env: { ...process.env, TERM: 'xterm-256color', COLUMNS: String(cols), LINES: '24' },
  })
  const frames = []
  const start = performance.now()
  child.onData(data => {
    const i = Math.floor((performance.now() - start) * fps / (1000 * speed))
    frames[i] = (frames[i] ?? '') + data
  })
  const timeout = setTimeout(() => child.kill('SIGKILL'), 30000)
  try {
    const { exitCode, signal } = await new Promise(resolve => child.onExit(resolve))
    if (signal || exitCode !== 0 || !frames.length) {
      throw Error('Capture failed in ' + cwd + ' (exit ' + exitCode + ', signal ' + signal + ', ' + frames.length + ' frames)')
    }
    return frames
  } finally {
    clearTimeout(timeout)
  }
}

// Measure every visible state before cropping. A completed spinner can be
// shorter than the list of active steps it replaces.
async function layout({ tracks, cols, theme, title, animated }) {
  await document.fonts.load('16px JetBrains')
  const root = document.body.appendChild(document.createElement('main'))
  root.style.cssText = 'width:max-content;color:' + theme.foreground + ';font:16px JetBrains'
  const header = root.appendChild(document.createElement('header'))
  const write = (term, data) => new Promise(resolve => term.write(data, resolve))
  const panels = []
  for (const [index, frames] of tracks.entries()) {
    const panel = root.appendChild(document.createElement('section'))
    panel.style.cssText = 'padding:12px 18px 16px;border-top:1px solid ' + theme.brightBlack
    if (tracks.length > 1) {
      const label = panel.appendChild(document.createElement('div'))
      label.textContent = index ? 'AFTER' : 'BEFORE'
      label.style.cssText = 'font:bold 12px Arial;letter-spacing:1.6px;margin-bottom:8px;color:' +
        (index ? theme.green : theme.yellow)
    }
    const host = panel.appendChild(document.createElement('div'))
    const term = new Terminal({ cols, rows: 24, theme, fontFamily: 'JetBrains, monospace',
      fontSize: 16, lineHeight: 1.15, scrollback: 0 })
    term.open(host)
    const screen = host.querySelector('.xterm-screen').getBoundingClientRect()
    let rows = 1
    for (const data of animated ? frames : [frames.join('')]) {
      if (!data) continue
      await write(term, data)
      for (let i = 23; i >= rows; i--) {
        if (term.buffer.active.getLine(i).translateToString(true)) {
          rows = i + 1
          break
        }
      }
    }
    host.style.cssText = 'overflow:hidden;width:' + screen.width + 'px;height:' + rows * screen.height / 24 + 'px'
    header.style.cssText = 'padding:14px 18px;white-space:pre-wrap;overflow-wrap:anywhere;width:' + screen.width + 'px'
    if (animated) term.reset()
    panels.push({ term, frames })
  }
  header.textContent = title
  header.style.height = header.clientHeight - 28 + 'px'
  window.draw = async ({ i, typed }) => {
    header.textContent = title.slice(0, typed)
    for (const { term, frames } of panels) {
      if (frames[i]) await write(term, frames[i])
    }
    await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))
  }
  return root.getBoundingClientRect().toJSON()
}

async function record(config) {
  const { file, command, theme, cols, dirs } = config
  const animated = file.endsWith('.gif')
  if (animated) execFileSync('ffmpeg', ['-version'])
  let browser
  const dir = mkdtempSync(join(tmpdir(), 'terminal-record-'))
  try {
    browser = await chromium.launch({ channel: 'chrome' })
    const page = await browser.newPage({ deviceScaleFactor: 1.5, viewport: { width: 1800, height: 1500 } })
    await prepareTerminal(page, theme)
    const tracks = []
    for (const cwd of dirs) tracks.push(await capture(cwd, config))
    const title = '$ ' + command.map(arg => /^[\w./:=-]+$/.test(arg) ? arg : "'" + arg.replaceAll("'", "'\\''") + "'").join(' ')
    const clip = await page.evaluate(layout, { tracks, cols, theme: themes[theme], title, animated })
    const output = join(dir, animated ? 'output.gif' : 'output.png')
    if (animated) {
      const length = Math.max(...tracks.map(track => track.length))
      const intro = 8
      for (let i = -intro; i < length; i++) {
        const typed = i < 0 ? Math.ceil(title.length * (intro + i + 1) / intro) : title.length
        await page.evaluate(frame => window.draw(frame), { i, typed })
        await page.screenshot({ clip, path: join(dir, (i + intro) + '.png') })
      }
      encodeGIF(join(dir, '%d.png'), length + intro, output)
    } else {
      await page.evaluate(() => window.draw({}))
      await page.screenshot({ clip, path: output })
    }
    copyFileSync(output, file)
    console.log(file)
  } finally {
    await browser?.close()
    rmSync(dir, { recursive: true, force: true })
  }
}

try {
  if (process.argv[2] === '--help') console.log(help)
  else await record(options(process.argv.slice(2)))
} catch (error) {
  console.error(error.message)
  process.exitCode = 1
}
