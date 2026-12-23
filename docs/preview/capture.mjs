// Record real PTY streams once, then replay the same bytes in both terminal themes.
import { execFileSync } from 'node:child_process'
import { spawn } from 'node-pty'
import { chmodSync, existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { inlineAnswers, inlineScenes, inlineSource } from './inline.mjs'
import { chromium } from 'playwright-core'

process.chdir(fileURLToPath(new URL('.', import.meta.url)))
const themes = {
  dark: {
    background: '#101822', foreground: '#e2ebf5', brightBlack: '#879db7',
    green: '#60dbb3', yellow: '#ffd078', cyan: '#69cffa', red: '#ff827c',
  },
  light: {
    white: '#16263b', brightWhite: '#16263b', background: '#f3f6fa', foreground: '#16263b', brightBlack: '#5f7288',
    green: '#007657', yellow: '#945600', cyan: '#006c99', red: '#aa3040',
  },
}
// The npm archive ships the macOS PTY helper without its executable bit.
const helper = `node_modules/node-pty/prebuilds/darwin-${process.arch}/spawn-helper`
if (process.platform === 'darwin' && existsSync(helper)) chmodSync(helper, 0o755)

const dir = mkdtempSync(join(tmpdir(), 'console-preview-'))
const fps = 10

// Each row sets the terminal width, cropped height and optional live interaction.
const scenes = [
  ...inlineScenes,
  ['status', 48, 11], ['layout', 48, 6], ['release', 56, 7, 'live'],
  ['prompts', 40, 6, 'input'], ['services', 54, 6, 'input'],
  ['logs', 38, 4, 'live'], ['resize', 44, 1, 'resize'],
  ['messages', 35, 6], ['validation', 38, 8], ['tree', 24, 8],
  ['boxes', 32, 4], ['tables', 24, 12],
]

async function record(name, cols, animation) {
  const bin = join(dir, name)
  const source = inlineSource(name, bin)
  const gallery = !source && !['status', 'layout', 'release', 'validation'].includes(name)
  execFileSync('go', ['-C', '../../examples', 'build', '-o', bin, source ?? (gallery ? './gallery' : './' + name)])
  const child = spawn(bin, gallery ? [name] : [], {
    cols, rows: 24, name: 'xterm-256color',
    env: { TERM: 'xterm-256color', LANG: 'en_US.UTF-8', HOME: dir, PATH: process.env.PATH },
  })
  const frames = []
  const widths = []
  let start
  const timers = []
  const later = (delay, fn) => timers.push(setTimeout(fn, delay))
  function interact() {
    const answers = { ...inlineAnswers, prompts: ['', 'storefront', '', 'y'], services: ['3, 1, 3'] }
    let delay = 0
    for (const answer of answers[name] ?? []) {
      delay += 700
      for (const char of answer + '\r') later(delay += 140, () => child.write(char))
    }
    if (animation === 'resize') {
      for (const [ms, width] of [[1000, 31], [1800, 16], [3100, 31], [3900, cols]]) {
        later(ms, () => {
          child.resize(width, 24)
          widths[Math.round((performance.now() - start) * fps / 1000)] = width
        })
      }
    }
  }
  later(15000, () => child.kill())
  child.onData(chunk => {
    if (start === undefined) {
      start = performance.now()
      interact()
    }
    const i = Math.round((performance.now() - start) * fps / 1000)
    frames[i] = (frames[i] ?? '') + chunk
  })
  const { exitCode: code } = await new Promise(resolve => child.onExit(resolve))
  timers.forEach(clearTimeout)
  if (code !== 0 || !frames.length || (animation && frames.length < 10)) {
    throw new Error('Could not record ' + name)
  }
  if (frames.join('').includes('sample-only')) throw new Error('Secret input was echoed')
  return { frames, widths, animation }
}

async function render(browser, name, cols, rows, { frames, widths, animation }, mode) {
  const page = await browser.newPage({ deviceScaleFactor: 2 })
  const font = readFileSync('node_modules/@fontsource/jetbrains-mono/files/jetbrains-mono-latin-500-normal.woff2')
  await page.addStyleTag({ path: 'node_modules/@xterm/xterm/css/xterm.css' })
  await page.addStyleTag({ content: `
    @font-face { font-family: JetBrains; src:url(data:font/woff2;base64,${font.toString('base64')}) }
    body { margin:0; background:${themes[mode].background} }
    .xterm-cursor, .xterm-scroll-area, .xterm .xterm-scrollable-element > .scrollbar { visibility:hidden }
  ` })
  await page.addScriptTag({ path: 'node_modules/@xterm/xterm/lib/xterm.js' })
  const clip = await page.evaluate(async ({ cols, rows, theme, crop, resize }) => {
    await document.fonts.load('16px JetBrains')
    const host = document.body.appendChild(document.createElement('div'))
    host.style.cssText = 'padding:14px 18px;width:max-content'
    if (resize) {
      document.body.style.background = theme.brightBlack
      host.style.background = theme.background
      host.style.overflow = 'hidden'
    }
    const term = new Terminal({ cols, rows: 24, theme, fontFamily: 'JetBrains, monospace',
      fontSize: 16, lineHeight: 1.12, scrollback: 0, allowTransparency: false })
    term.open(host)
    window.draw = (data, width) => {
      // The PTY already resized the application. Mask unused columns here so
      // replaying the previous progress line cannot reflow it into a second row.
      if (width) host.style.width = (screen.width * width / cols) + 'px'
      return new Promise((resolve, reject) => term.write(data, () => {
        requestAnimationFrame(() => requestAnimationFrame(() => {
          if (term.buffer.active.cursorY > rows && !crop) return reject(new Error('Output exceeds crop'))
          resolve()
        }))
      }))
    }
    await window.draw('\x1b[?25l')
    const screen = host.querySelector('.xterm-screen').getBoundingClientRect()
    // Clip the next row before adding the outer margin to a partial preview.
    if (crop) host.style.clipPath = 'inset(0 0 ' + (screen.height * (24 - rows) / 24 + 14) + 'px 0)'
    return { x: 0, y: 0, width: screen.width + 36, height: screen.height / 24 * rows + 28 }
  }, { cols, rows, theme: themes[mode], crop: name === 'layout', resize: animation === 'resize' })
  const path = '../assets/' + name + '-' + mode
  if (animation) {
    for (let i = 0; i < frames.length; i++) {
      await page.evaluate(([chunk, width]) => window.draw(chunk, width), [frames[i] ?? '', widths[i]])
      await page.screenshot({ clip, path: join(dir, name + mode + i + '.png') })
    }
    // Hold the completed summary before the loop starts again.
    execFileSync('ffmpeg', ['-loglevel', 'error', '-y', '-framerate', String(fps),
      '-i', join(dir, name + mode + '%d.png'), '-frames:v', String(frames.length),
      '-filter_complex', 'split[a][b];[a]palettegen[p];[b][p]paletteuse=dither=none',
      '-loop', '0', '-final_delay', '200', path + '.gif'])
  } else {
    await page.evaluate(chunk => window.draw(chunk), frames.join(''))
  }
  await page.screenshot({ clip, path: path + '.png' })
  await page.close()
  console.log(name, mode, clip.width, clip.height)
}

let browser
try {
  browser = await chromium.launch({ channel: 'chrome' })
  const selected = process.argv.slice(2).flatMap(arg => arg === 'inline' ? inlineScenes.map(([name]) => name) : [arg])
  if (selected.some(key => !scenes.some(([name]) => name === key))) throw new Error('Unknown preview')
  for (const [name, cols, rows, animation] of scenes) {
    if (selected.length && !selected.includes(name)) continue
    console.log('Recording', name)
    const frames = await record(name, cols, animation)
    await Promise.all(Object.keys(themes).map(mode => render(browser, name, cols, rows, frames, mode)))
  }
} finally {
  await browser?.close()
  rmSync(dir, { recursive: true, force: true })
}
