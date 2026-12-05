const box = document.querySelector('.doc-search')
const field = box.querySelector('input')
const panel = box.querySelector('.results')
const messages = {en:['No results','Search unavailable'], 'zh-Hans':['没有找到结果','暂时无法搜索'], 'zh-Hant':['找不到結果','暫時無法搜尋'] }[document.documentElement.lang]
let loading, generation = 0
function closePanel() { generation++; panel.hidden = true }
async function search() {
  const id = ++generation
  const terms = field.value.trim().normalize('NFKC').toLowerCase().split(/\s+/u).filter(Boolean)
  if (!terms.length) return closePanel()
  try {
    loading ??= fetch(field.dataset.index).then(r => { if (!r.ok) throw Error(); return r.json() }).catch(e => { loading = null; throw e })
    const docs = await loading
    if (id !== generation) return
    const matches = docs.map(d => {
      const title = d.title.normalize('NFKC').toLowerCase(), text = d.text.normalize('NFKC').toLowerCase()
      return [terms.every(t => text.includes(t) || title.includes(t)) ? 1 + terms.filter(t => title.includes(t)).length : 0, d]
    }).filter(([score]) => score).sort((a,b) => b[0]-a[0]).slice(0,12)
    panel.replaceChildren()
    for (const [,d] of matches) {
      const a = document.createElement('a'); a.href = d.url; a.textContent = `${d.page} · ${d.title}`; panel.append(a)
    }
    if (!matches.length) panel.textContent = messages[0]
  } catch { if (id !== generation) return; panel.textContent = messages[1] }
  panel.hidden = false
}
field.addEventListener('input', search)
field.addEventListener('focus', search)
box.addEventListener('focusout', e => { if (!box.contains(e.relatedTarget)) closePanel() })
box.addEventListener('keydown', e => {
  if (e.key === 'Escape') { field.focus(); closePanel() }
  if (e.key === 'Enter' && e.target === field && !panel.hidden && !e.isComposing) panel.querySelector('a')?.click()
})
panel.addEventListener('click', closePanel)
