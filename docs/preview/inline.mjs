// Compile the Go snippet directly below each generated inline preview. Only the
// recording gets delays, so the examples and their tests remain fast.
import { readFileSync, writeFileSync } from 'node:fs'

const readme = readFileSync(new URL('../../README.md', import.meta.url), 'utf8')
const code = new Map()
export const inlineScenes = []
for (const match of readme.matchAll(/<img src="\.\/docs\/assets\/((?:api|example|guide)-[\w-]+)-light\.(gif|png)" width="(\d+)"[^>]*>\s*<\/picture>\s*```go\n([\s\S]*?)\n```/g)) {
  const [, name, ext, width, snippet] = match
  code.set(name, snippet)
  // Display width includes the outer margin and 9.6 pixels per terminal cell.
  const cols = Math.round((Number(width) - 36) / 9.6)
  const rows = {
    'guide-upload': 2, 'guide-modules': 1,
    'api-newloader': 1, 'api-newsteploader': 1, 'api-newprogress': 1,
    'api-loader': 1, 'api-steploader': 1, 'api-task': 1, 'api-progress': 1,
    'api-each': 2, 'api-askrequired': 4, 'api-choosemany': 6, 'api-asksecret': 2,
    'example-output': 4, 'example-loader': 2, 'example-progress': 1,
    'example-prompts': 3, 'example-selection': 5, 'example-deployment-recipe': 11,
    'example-messages': 5, 'example-trees': 5, 'example-boxes': 3, 'example-tables': 6,
    'example-text': 8,
  }[name]
  if (!rows) throw new Error('Missing capture height for ' + name)
  inlineScenes.push([name, cols, rows, ext === 'gif' ? 'live' : undefined])
}

export const inlineAnswers = {
  'api-askrequired': ['', 'storefront'],
  'api-choosemany': ['3, 1, 3'],
  'api-asksecret': ['sample-only'],
  'example-prompts': ['storefront', 'staging', 'yes'],
  'example-selection': ['2', 'sample-only'],
}

export function inlineSource(name, bin) {
  let body = code.get(name)
  if (!body) return
  // Leave completed steps visible before the next terminal update.
  body = body.replace(/^(loader\.(?:Update|Success)|download\.Success|publish\.Fail|steps\.Complete|progress\.(?:Step|Add|Complete)|fmt\.Fprintln)/gm, 'pause()\n$1')
    .replace('func() error { return nil }', 'func() error { pause(); return nil }')
    .replace('checked = append', 'pause(); checked = append')
  // The guide accepts real callbacks and propagates errors to its caller.
  if (name.startsWith('guide-')) {
    const callbacks = name === 'guide-upload' ? `
check := func() error { pause(); return nil }
upload := func(string) error { time.Sleep(450 * time.Millisecond); return nil }
` : ''
    body = `${callbacks}
if err := func() error {
${body}
return nil
}(); err != nil { panic(err) }`
  }
  const imports = ['"goforj.dev/console"']
  if (body.includes('fmt.')) imports.push('"fmt"')
  const delay = body.includes('pause()')
  if (delay) imports.push('"time"')
  const file = bin + '.go'
  writeFileSync(file, `package main
import (${imports.join('\n')})
func main() {
${delay ? 'pause := func() { time.Sleep(950 * time.Millisecond) }' : ''}
${body}
}
`)
  return file
}
