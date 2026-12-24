import { execFileSync } from 'node:child_process'
import { chmodSync, existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('.', import.meta.url))
export const themes = {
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
const helper = join(root, `node_modules/node-pty/prebuilds/darwin-${process.arch}/spawn-helper`)
if (process.platform === 'darwin' && existsSync(helper)) chmodSync(helper, 0o755)

export const fps = 10

export async function prepareTerminal(page, mode) {
  const font = readFileSync(join(root, 'node_modules/@fontsource/jetbrains-mono/files/jetbrains-mono-latin-500-normal.woff2'))
  await page.addStyleTag({ path: join(root, 'node_modules/@xterm/xterm/css/xterm.css') })
  await page.addStyleTag({ content: `
    @font-face { font-family: JetBrains; src:url(data:font/woff2;base64,${font.toString('base64')}) }
    body { margin:0; background:${themes[mode].background} }
    .xterm-cursor, .xterm-scroll-area, .xterm .xterm-scrollable-element > .scrollbar { visibility:hidden }
  ` })
  await page.addScriptTag({ path: join(root, 'node_modules/@xterm/xterm/lib/xterm.js') })
}

export function encodeGIF(pattern, count, output) {
  // Generate the palette first so FFmpeg need not buffer the entire decoded recording.
  const input = ['-loglevel', 'error', '-y', '-framerate', String(fps), '-i', pattern]
  const palette = pattern.replace('%d.png', 'palette.png')
  execFileSync('ffmpeg', [...input, '-vf', 'palettegen', '-frames:v', '1', palette])
  execFileSync('ffmpeg', [...input, '-i', palette, '-frames:v', String(count),
    '-filter_complex', 'paletteuse=dither=none', '-loop', '0', '-final_delay', '200', output])
}
