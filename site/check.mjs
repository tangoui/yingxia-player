import assert from 'node:assert/strict'
import { lstat, readFile, readdir } from 'node:fs/promises'
import path from 'node:path'
import { parse } from 'parse5'

const base = 'https://tangoui.github.io/yingxia-player/'
const output = process.argv[2]
assert(output, 'Usage: npm run check -- <output-directory>')
const languages = [['zh-Hans', ''], ['zh-Hant', 'zh-hant/'], ['en', 'en/']]
const sections = ['', 'guide/', 'build/', 'troubleshooting/', 'demo-credits/']
const assets = ['.nojekyll', 'assets/LICENSE.txt', 'assets/icon.png', 'assets/style.css', 'assets/search.js', ...languages.map(([lang]) => `assets/search-${lang}.json`)]
assets.push('assets/catalog.webp', 'assets/audio.webp', ...languages.map(([lang]) => `assets/language-${lang}.webp`))
const pages = new Map()
const links = []

function visit(node, callback) {
  callback(node)
  for (const child of node.childNodes ?? []) visit(child, callback)
}

async function files(folder) {
  const entries = await readdir(path.join(output, folder), { withFileTypes: true })
  const result = []
  for (const entry of entries) {
    const name = path.posix.join(folder, entry.name)
    assert(!entry.isSymbolicLink(), `Unexpected symbolic link: ${name}`)
    if (entry.isDirectory()) result.push(...await files(name))
    else result.push(name)
  }
  return result
}

const expected = [...assets]
for (const [language, prefix] of languages) {
  for (const section of sections) {
    const route = prefix + section
    const file = route + 'index.html'
    expected.push(file)
    const ids = new Set()
    const switches = new Map()
    const currentPages = []
    let pageLanguage
    let headings = 0
    visit(parse(await readFile(path.join(output, file), 'utf8')), node => {
      if (!node.attrs) return
      const attrs = Object.fromEntries(node.attrs.map(({ name, value }) => [name, value]))
      if (node.tagName === 'html') pageLanguage = attrs.lang
      if (node.tagName === 'h1') headings++
      if (attrs.id) {
        assert(!ids.has(attrs.id), `${file}: duplicate anchor ${attrs.id}`)
        ids.add(attrs.id)
      }
      if (node.tagName === 'a' && attrs.hreflang) switches.set(attrs.hreflang, attrs.href)
      if (attrs['aria-current'] === 'page') currentPages.push(attrs.href)
      for (const attr of ['href', 'src']) {
        if (attrs[attr]) links.push([file, route, attrs[attr]])
      }
    })
    assert.equal(pageLanguage, language, file)
    assert.equal(headings, 1, file)
    assert.deepEqual(currentPages, [new URL(route, base).pathname], file)
    assert.deepEqual(switches, new Map(languages.map(([lang, other]) =>
      [lang, new URL(other + section, base).pathname])), file)
    pages.set(route, ids)
  }
}
assert.deepEqual((await files('')).sort(), expected.sort(), 'Unexpected files in the Pages artifact')
let localLinks = 0
for (const [file, route, href] of links) {
  const url = new URL(href, new URL(route, base))
  if (url.origin !== new URL(base).origin) continue
  assert(url.href.startsWith(base), `${file}: ${href} escapes the project path`)
  const target = decodeURI(url.pathname.slice(new URL(base).pathname.length))
  const ids = pages.get(target)
  if (ids) {
    if (url.hash) assert(ids.has(decodeURIComponent(url.hash.slice(1))), `${file}: missing anchor ${href}`)
  } else {
    const asset = await lstat(path.join(output, target))
    assert(asset.isFile(), `${file}: missing asset ${href}`)
  }
  localLinks++
}
console.log(`Checked ${pages.size} localized pages, ${localLinks} local links and anchors, and ${assets.length} static files.`)

for (const [lang, prefix] of languages) {
  const index = JSON.parse(await readFile(path.join(output, `assets/search-${lang}.json`), 'utf8'))
  assert(index.length >= sections.length)
  for (const item of index) {
    const u = new URL(item.url, base)
    const route = u.pathname.slice(new URL(base).pathname.length)
    assert(sections.some(section => route === prefix + section) && pages.get(route)?.has(u.hash.slice(1)) && item.text.trim())
  }
}
