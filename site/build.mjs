import { copyFile, mkdir, readFile, stat, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { createHash } from 'node:crypto'
import { fileURLToPath } from 'node:url'
import MarkdownIt from 'markdown-it'

const root = fileURLToPath(new URL('../', import.meta.url))
const siteURL = 'https://tangoui.github.io/yingxia-player/'
const repository = 'https://github.com/tangoui/yingxia-player'
const sections = ['', 'guide/', 'build/', 'troubleshooting/', 'demo-credits/']
const cssVersion = createHash('sha256').update(await readFile(new URL('style.css', import.meta.url))).digest('hex').slice(0, 12)
const locales = [
  {
    id: 'zh-Hans', name: '简体中文', prefix: '', brand: '影匣',
    navigation: ['首页', '用户指南', '安装与构建', '疑难排解', '演示资源'],
    description: '影匣是支持 macOS、Windows 和 Linux 的桌面媒体播放器。',
    sectionsLabel: '文档', languageLabel: '语言',
    attribution: 'cmd/yingxia-demo-source/ATTRIBUTION.md', suffix: '',
  },
  {
    id: 'zh-Hant', name: '繁體中文', prefix: 'zh-hant/', brand: '影匣',
    navigation: ['首頁', '使用指南', '安裝與建置', '疑難排解', '示範資源'],
    description: '影匣是支援 macOS、Windows 和 Linux 的桌面媒體播放器。',
    sectionsLabel: '文件', languageLabel: '語言',
    attribution: 'docs/demo-attribution.zh-Hant.md', suffix: '.zh-Hant',
  },
  {
    id: 'en', name: 'English', prefix: 'en/', brand: 'Yingxia',
    navigation: ['Home', 'User guide', 'Installation', 'Troubleshooting', 'Demo credits'],
    description: 'Yingxia is a desktop media player for macOS, Windows, and Linux.',
    sectionsLabel: 'Documentation', languageLabel: 'Language',
    attribution: 'docs/demo-attribution.en.md', suffix: '.en',
  },
]

const pages = locales.flatMap(locale => {
  const { suffix, attribution } = locale
  const sources = [`README${suffix}.md`, `docs/guide${suffix}.md`, `docs/libmpv${suffix}.md`,
    `docs/known-issues${suffix}.md`, attribution]
  return sections.map((section, index) => ({
    locale, section, source: sources[index], route: locale.prefix + section,
  }))
})
const routes = new Map(pages.map(page => [page.source, page.route]))
const assets = new Map([['icon.png', 'assets/icon.png'], ['LICENSE', 'assets/LICENSE.txt']])
for (const name of ['catalog', 'audio', ...locales.map(l => 'language-' + l.id)]) {
  assets.set(`docs/images/${name}.webp`, `assets/${name}.webp`)
}
const publicFiles = new Set(['tan.json', 'cmd/yingxia-probe/main.go',
  'cmd/yingxia-demo-source/catalog.json', 'cmd/yingxia-demo-source/live.m3u'])
const markdown = new MarkdownIt({ html: false })
const escape = markdown.utils.escapeHtml
const href = route => new URL(route, siteURL).pathname

async function rewrite(source, url) {
  if (url.startsWith(siteURL)) {
    const local = new URL(url)
    return local.pathname + local.search + local.hash
  }
  if (/^(?:[a-z]+:|\/\/)/i.test(url) || url.startsWith('#')) return url
  const [, relative, tail] = /^([^?#]*)(.*)$/u.exec(url)
  const target = path.posix.normalize(path.posix.join(path.posix.dirname(source), decodeURI(relative)))
  const info = await stat(path.join(root, target))
  if (!info.isFile()) throw new Error(`${source}: link does not target a file: ${url}`)
  if (routes.has(target)) return href(routes.get(target)) + tail
  if (assets.has(target)) return href(assets.get(target))
  if (publicFiles.has(target)) return `${repository}/blob/main/${target}${tail}`
  throw new Error(`${source}: unmapped relative link: ${url}`)
}

async function updateLinks(tokens, source) {
  for (const token of tokens) {
    const attribute = token.type === 'link_open' ? 'href' : token.type === 'image' ? 'src' : null
    if (attribute) token.attrSet(attribute, await rewrite(source, token.attrGet(attribute)))
    if (token.children) await updateLinks(token.children, source)
  }
}

const indexes = new Map()
async function render(page) {
  const { locale, route, source, section } = page
  const environment = {}
  const tokens = markdown.parse(await readFile(path.join(root, source), 'utf8'), environment)
  await updateLinks(tokens, source)
  const title = tokens[1].content
  const names = ['简体中文', '繁體中文', 'English']
  if (tokens[4]?.type === 'inline' && names.every(name => tokens[4].content.includes(name))) {
    tokens.splice(3, 3)
    if (tokens[4]?.type === 'inline' && tokens[4].content.startsWith('[')) tokens.splice(3, 3)
  }
  const entries = []
  let entry
  for (const [i, token] of tokens.entries()) {
    if (token.type === 'heading_open') {
      const id = `section-${entries.length + 1}`
      token.attrSet('id', id)
      entry = { title: tokens[i + 1].content, page: locale.navigation[sections.indexOf(section)], url: href(route) + '#' + id, text: '' }
      entries.push(entry)
    } else if (entry && token.type === 'inline') {
      entry.text += ' ' + (token.children ?? []).map(child => child.content).join('')
    } else if (entry && ['code_block', 'fence'].includes(token.type)) entry.text += ' ' + token.content
  }
  indexes.set(page, entries)
  const searchLabel = { 'zh-Hans': '搜索文档', 'zh-Hant': '搜尋文件', en: 'Search documentation' }[locale.id]
  const body = markdown.renderer.render(tokens, markdown.options, environment)
  const nav = sections.map((item, index) => {
    const current = item === section ? ' aria-current="page"' : ''
    return `<a href="${href(locale.prefix + item)}"${current}>${escape(locale.navigation[index])}</a>`
  }).join('')
  const languages = locales.map(other => {
    const current = other.id === locale.id ? ' aria-current="true"' : ''
    return `<a href="${href(other.prefix + section)}" lang="${other.id}" hreflang="${other.id}"${current}>${other.name}</a>`
  }).join('')
  const alternates = locales.map(other =>
    `<link rel="alternate" hreflang="${other.id}" href="${new URL(other.prefix + section, siteURL)}">`
  ).join('\n  ')
  const caption = title === locale.brand ? title : `${title} · ${locale.brand}`
  return `<!doctype html>
<html lang="${locale.id}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="description" content="${escape(locale.description)}">
  <title>${escape(caption)}</title>
  <link rel="canonical" href="${new URL(route, siteURL)}">
  ${alternates}
  <link rel="icon" href="${href(assets.get('icon.png'))}">
  <link rel="stylesheet" href="${href('assets/style.css')}?v=${cssVersion}">
</head>
<body>
  <header class="site-header">
    <div class="header-inner">
      <a class="brand" href="${href(locale.prefix)}"><img src="${href(assets.get('icon.png'))}" width="32" height="32" alt="">${locale.brand}</a>
      <div class="doc-search" role="search"><svg width="16" height="16" class="search-glyph" aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 5 5"/></svg><input type="search" aria-label="${searchLabel}" placeholder="${searchLabel}" data-index="${href('assets/search-' + locale.id + '.json')}"><div class="results" hidden></div></div>
      <div class="header-tools">
        <details class="language-picker">
          <summary aria-label="${locale.languageLabel}: ${locale.name}">${locale.name}</summary>
          <nav class="languages" aria-label="${locale.languageLabel}">${languages}</nav>
        </details>
        <a href="${repository}">GitHub ↗</a>
      </div>
    </div>
  </header>
  <div class="layout">
    <nav class="sections" aria-label="${locale.sectionsLabel}">${nav}<a href="${repository}">GitHub</a></nav>
    <main>
      ${body}
    </main>
  </div>
<script defer src="${href('assets/search.js')}"></script>
</body>
</html>
`
}

const output = process.argv[2]
if (!output || process.argv.length !== 3) throw new Error('Usage: npm run build -- <new-output-directory>')
const documents = await Promise.all(pages.map(render))
await mkdir(output)
await mkdir(path.join(output, 'assets'))
for (const [source, target] of assets) await copyFile(path.join(root, source), path.join(output, target))
await copyFile(new URL('style.css', import.meta.url), path.join(output, 'assets/style.css'))
await copyFile(new URL('search.js', import.meta.url), path.join(output, 'assets/search.js'))
for (const locale of locales) await writeFile(path.join(output, `assets/search-${locale.id}.json`), JSON.stringify(pages.filter(page => page.locale === locale).flatMap(page => indexes.get(page))))
await writeFile(path.join(output, '.nojekyll'), '')
for (const [index, page] of pages.entries()) {
  const folder = path.join(output, page.route)
  await mkdir(folder, { recursive: true })
  await writeFile(path.join(folder, 'index.html'), documents[index])
}
console.log(`Built ${pages.length} pages in ${output} for ${new URL(siteURL).pathname}`)
