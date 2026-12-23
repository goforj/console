// Record real PTY streams once, then replay the same bytes in both terminal themes.
import { execFileSync } from 'node:child_process'
import { spawn } from 'node-pty'
import { chmodSync, existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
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

async function record(name, cols) {
  const bin = join(dir, name)
  execFileSync('go', ['-C', '../../examples', 'build', '-o', bin, './' + name])
  const child = spawn(bin, [], {
    cols, rows: 24, name: 'xterm-256color',
    env: { TERM: 'xterm-256color', LANG: 'en_US.UTF-8', HOME: dir, PATH: process.env.PATH },
  })
  const frames = []
  let start
  child.onData(chunk => {
    start ??= performance.now()
    const i = Math.round((performance.now() - start) * fps / 1000)
    frames[i] = (frames[i] ?? '') + chunk
  })
  const { exitCode: code } = await new Promise(resolve => child.onExit(resolve))
  if (code !== 0 || !frames.length || (name === 'release' && frames.length < 50)) {
    throw new Error('Could not record ' + name)
  }
  return frames
}

async function render(browser, name, cols, rows, frames, mode) {
  const page = await browser.newPage({ deviceScaleFactor: 2 })
  const font = readFileSync('node_modules/@fontsource/jetbrains-mono/files/jetbrains-mono-latin-500-normal.woff2')
  await page.addStyleTag({ path: 'node_modules/@xterm/xterm/css/xterm.css' })
  await page.addStyleTag({ content: `
    @font-face { font-family: JetBrains; src:url(data:font/woff2;base64,${font.toString('base64')}) }
    body { margin:0; background:${themes[mode].background} }
    .xterm-cursor, .xterm-scroll-area, .xterm .xterm-scrollable-element > .scrollbar { visibility:hidden }
  ` })
  await page.addScriptTag({ path: 'node_modules/@xterm/xterm/lib/xterm.js' })
  const clip = await page.evaluate(async ({ cols, rows, theme, crop }) => {
    await document.fonts.load('16px JetBrains')
    const host = document.body.appendChild(document.createElement('div'))
    host.style.cssText = 'padding:14px 18px;width:max-content'
    const term = new Terminal({ cols, rows: 24, theme, fontFamily: 'JetBrains, monospace',
      fontSize: 16, lineHeight: 1.12, scrollback: 0, allowTransparency: false })
    term.open(host)
    window.draw = data => new Promise((resolve, reject) => term.write(data, () => {
      requestAnimationFrame(() => requestAnimationFrame(() => {
        if (term.buffer.active.cursorY > rows && !crop) return reject(new Error('Output exceeds crop'))
        resolve()
      }))
    }))
    await window.draw('\x1b[?25l')
    const screen = host.querySelector('.xterm-screen').getBoundingClientRect()
    // Clip the next row before adding the outer margin to a partial preview.
    host.style.clipPath = 'inset(0 0 ' + (screen.height * (24 - rows) / 24 + 14) + 'px 0)'
    return { x: 0, y: 0, width: screen.width + 36, height: screen.height / 24 * rows + 28 }
  }, { cols, rows, theme: themes[mode], crop: name === 'layout' })
  const path = '../assets/' + name + '-' + mode
  if (name === 'release') {
    for (let i = 0; i < frames.length; i++) {
      await page.evaluate(chunk => window.draw(chunk), frames[i] ?? '')
      await page.screenshot({ clip, path: join(dir, mode + i + '.png') })
    }
    // Hold the completed summary before the loop starts again.
    execFileSync('ffmpeg', ['-loglevel', 'error', '-y', '-framerate', String(fps),
      '-i', join(dir, mode + '%d.png'), '-frames:v', String(frames.length),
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
  for (const [name, cols, rows] of [['status', 48, 11], ['layout', 48, 6], ['release', 56, 7]]) {
    const frames = await record(name, cols)
    for (const mode of Object.keys(themes)) await render(browser, name, cols, rows, frames, mode)
  }
} finally {
  await browser?.close()
  rmSync(dir, { recursive: true, force: true })
}
