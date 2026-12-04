const fs = require('node:fs/promises');
const path = require('node:path');
const { pathToFileURL } = require('node:url');
const { chromium } = require('playwright-core');

const [prototype, output] = process.argv.slice(2);
const edge = process.env.EDGE_BIN || '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge';
const cases = [
  ['settings', 'go("settings")'],
  ['settings-dm', 'go("settings"); stJump("dm")'],
  ['settings-keys', 'go("settings"); stJump("keys")'],
  ['settings-about', 'go("settings"); stJump("about")'],
  ['local', 'go("local")'],
  ['local-player', 'go("local"); openLocal(0,1)'],
  ['local-info', 'go("local"); openLocal(0,1); P.tab="src"; renderSide()'],
  ['welcome', 'go("welcome")'],
  ['import', 'openImport(); document.querySelector("#impurl").value="https://example.com/tvbox.json"; runImport()'],
  ['link', 'openLink(); document.querySelector("#lnk").value="https://example.com/preview.m3u8"; detLink("https://example.com/preview.m3u8")'],
  ['notif', 'toggleNotif()'],
  ['search', 'openSearch("夜")'],
  ['results', 'showResults("夜")'],
  ['fail', 'openPlayer(0); setSrc(3,0)'],
  ['mini', 'openPlayer(0); toggleMini()'],
  ['home', ''],
  ['tv', 'go("剧集")'],
  ['film', 'go("电影")'],
  ['variety', 'go("综艺")'],
  ['anime', 'go("动漫")'],
  ['documentary', 'go("纪录片")'],
  ['short', 'go("短剧")'],
  ['live', 'go("live")'],
  ['follow', 'go("follow")'],
  ['history', 'go("history")'],
  ['sources', 'go("sources"); document.querySelectorAll(".cfg .u")[2].textContent="https://example.net/iptv.m3u"'],
  ['settings-play', 'go("settings"); stJump("play")'],
  ['settings-subtitle', 'go("settings"); stJump("subt")'],
  ['settings-network', 'go("settings"); stJump("net")'],
  ['settings-storage', 'go("settings"); stJump("store")'],
  ['player', 'openPlayer(0)'],
  ['player-sources', 'openPlayer(0); P.tab="src"; renderSide()'],
  ['player-info', 'openPlayer(0); P.tab="info"; renderSide()'],
  ['player-danmaku', 'openPlayer(0)'],
  ['light', 'document.body.dataset.mode="light"; document.body.dataset.accent="jade"'],
  ['card-hover', 'go("电影")', '.card .pic'],
  ['nav-hover', '', '[data-k="电影"]'],
  ['import-busy', 'openImport(); document.querySelector("#impurl").value="https://example.com/tvbox.json"; runImport()']
];

// A second, user-reachable state for each of the first-round captures.
const controls = [
  '.stnav button:nth-child(2)', '.stnav button:first-child', '.krow', '.stnav button:nth-child(2)',
  '.lgrid .card .pic', '.pbody .fi', '.pbot .cb', '.wcard', '.mdf .btn.pri',
  '.mdf .btn.pri', '.ntf .ni', '.sitem:nth-of-type(3)', '.ritem', '.pfail .btn.pri',
  '.minictl .x', '.hero .list button:nth-child(2)', '.grid .card .pic', '.grid .card:nth-child(2) .pic',
  '.grid .card .pic', '.grid .card .pic', '.grid .card .pic', '.grid .card .pic',
  '.lchans .ch', '.fitem', '.fitem', '.cfg .btn', '.stnav button:first-child',
  '#st-subt .stseg button:last-child', '.stnav button:nth-child(2)', '.stnav button:nth-child(2)',
  '.pbody .ep:nth-child(2)', '.lines button:nth-child(2)', '.minirel .card .pic',
  '#seek', '.hero .list button:nth-child(2)', '.grid .card:nth-child(2) .pic',
  '[data-k="综艺"]', '.mdf .btn.ghost',
];
const legacyCount = cases.length;
for (const [index, [name, setup]] of cases.slice().entries()) {
  cases.push([name + '-interaction', setup, controls[index]]);
}

async function captureCases(browser) {
  const page = await browser.newPage({ viewport: { width: 1440, height: 920 }, deviceScaleFactor: 2 });
  const errors = [];
  page.on('pageerror', error => errors.push(error));
  await page.addInitScript(() => {
    let seed = 42;
    Math.random = () => ((seed = (1664525 * seed + 1013904223) >>> 0) / 4294967296);
  });
  const selection = process.env.YINGXIA_VISUAL_CASE;
  const boundsPath = path.join(output, 'prototype', 'bounds.json');
  const measurements = selection ? JSON.parse(await fs.readFile(boundsPath, 'utf8')) : {};
  const interactionPath = path.join(output, 'prototype', 'interactions.json');
  const interactions = selection ? JSON.parse(await fs.readFile(interactionPath, 'utf8')) : {};
  for (const [index, [name, setup, hover]] of cases.entries()) {
    if (selection && name !== selection) continue;
    const interaction = index >= legacyCount;
    const baseName = name.replace(/-interaction$/, '');
    await page.mouse.move(0, 0);
    await page.goto(pathToFileURL(path.resolve(prototype)).href);
    await page.evaluate(({name, setup}) => {
      const drawScene = scene;
      scene = (canvas, getState) => drawScene(canvas, () => ({...getState(), playing: false}));
      (0, eval)(setup);
      stopHero();
      if (P) {
        clearInterval(P.tick);
        clearInterval(P.dmT);
        if (!P.s.local) P.t = 1044;
        updP();
        // Hold the initial control state even when taking a screenshot takes
        // longer than the player's pointer-inactivity timeout.
        const video = document.querySelector('#vid');
        const showControls = () => {
          if (!video.classList.contains('ui')) video.classList.add('ui');
        };
        showControls();
        new MutationObserver(showControls).observe(video, {attributes:true, attributeFilter:['class']});
        document.querySelector('#flash').classList.remove('show');
      }
      document.querySelectorAll('.dpanel, #win *').forEach(el => {
        el.style.scrollBehavior = 'auto';
      });
      if (cur === 'settings' && name !== 'settings') {
        document.querySelector('.stnav button.on').click();
      }
      if (name === 'mini') {
        document.querySelectorAll('.toast').forEach(el => el.classList.remove('show'));
      }
    }, {name:baseName, setup});
    await page.addStyleTag({ content: '.dpanel,.skiptip {display:none} .hero .bar i.on::after {animation:none;transform:scaleX(0)} .dmprev span {animation-play-state:paused}' });
    if (baseName === 'import') await page.waitForFunction(() => document.querySelector('#impgo').textContent === '完成');
    if (baseName === 'search') await page.locator('.sall').waitFor();
    if (baseName === 'mini') await page.mouse.move(1240, 800);
    if (hover && interaction) {
      // Locator.hover scrolls the page to the center of a partially clipped box.
      // Use the visible part of the target without changing the scenario’s scroll.
      await page.waitForTimeout(240);
      const target = page.locator(hover).first();
      const point = await target.evaluate(el => {
        const win = document.querySelector('#win').getBoundingClientRect();
        const box = el.getBoundingClientRect();
        let left = Math.max(win.left, box.left), right = Math.min(win.right, box.right);
        let top = Math.max(win.top, box.top), bottom = Math.min(win.bottom, box.bottom);
        for (let parent = el.parentElement; parent && parent.id !== 'win'; parent = parent.parentElement) {
          const style = getComputedStyle(parent);
          const bounds = parent.getBoundingClientRect();
          if (style.overflowX !== 'visible') { left = Math.max(left, bounds.left); right = Math.min(right, bounds.right); }
          if (style.overflowY !== 'visible') { top = Math.max(top, bounds.top); bottom = Math.min(bottom, bounds.bottom); }
        }
        if (right <= left || bottom <= top) throw new Error('Target is clipped');
        const x = (left + right) / 2, y = (top + bottom) / 2;
        if (!el.contains(document.elementFromPoint(x, y))) throw new Error('Target is covered');
        return {x, y, logicalX:x - win.x, logicalY:y - win.y};
      });
      const click = baseName === 'settings-subtitle';
      if (click) {
        await page.mouse.click(point.x, point.y);
      } else {
        await page.mouse.move(point.x, point.y);
      }
      interactions[name] = {selector:hover, x:point.logicalX, y:point.logicalY, click};
    } else if (hover) {
      await page.locator(hover).first().hover({timeout:3000});
    }
    await page.waitForTimeout(hover ? 550 : 420);
    if (baseName === 'player-danmaku') {
      await page.evaluate(() => {
        const values = [['细节控狂喜', '#fff'], ['前方高能！！', '#ffd166'], ['这一帧可以当壁纸', '#7bdff2']];
        values.forEach(([caption, color], index) => {
          addDm(caption, color);
          const el = document.querySelector('#dm').lastElementChild;
          el.style.animation = 'none';
          el.style.left = (20 + index * 115) + 'px';
        });
      });
    }
    const id = String(index + 1).padStart(2, '0') + '-' + name;
    const window = page.locator('#win');
    const box = await window.boundingBox();
    if (box.width !== 1360 || box.height !== 860) throw new Error('Unexpected prototype window size: ' + JSON.stringify(box));
    measurements[id] = await window.evaluate(win => {
      const selectors = ['.side','.brand','.nav button','.top','.search','.page','.hero','.hero .info','.hero .list','.sech','.card .pic','.filters','.grid','.pside','.vid','.pbot','.dmbar','.ptabs','.pbody','.pside .shead','.pside .minirel .pic','.pfail','.player.mini','.sbox','.ritem','.live','.lgroups','.lchans','.lv','.epg','.fitem','.cfg','.drop','.fchips','.lgrid','.stnav','.stsec','.stcard','.srow','.welcome','.wcards','.mdbox','.fld','.ntf'];
      const origin = win.getBoundingClientRect();
      return Object.fromEntries(selectors.flatMap(selector => {
        const rects = [...win.querySelectorAll(selector)].map(el => el.getBoundingClientRect()).filter(r => r.width && r.height).slice(0, 8);
        return rects.length ? [[selector, rects.map(r => [r.x - origin.x, r.y - origin.y, r.width, r.height])]] : [];
      }));
    });
    const sceneName = {'local-player': 'local', mini: 'mini', live: 'live', player: 'stream'}[name];
    if (sceneName) {
      const canvas = page.locator(name === 'live' ? '#lcv' : '#cv');
      const png = await canvas.evaluate(node => node.toDataURL('image/png').split(',')[1]);
      await fs.writeFile(path.join(output, 'art', 'scene-' + sceneName + '.png'), Buffer.from(png, 'base64'));
    }
    await window.screenshot({ path: path.join(output, 'prototype', id + '.png') });
  }
  if (errors.length) throw new AggregateError(errors, 'Prototype script errors');
  await fs.writeFile(path.join(output, 'prototype', 'bounds.json'), JSON.stringify(measurements, null, 2));
  await fs.writeFile(interactionPath, JSON.stringify(interactions, null, 2));
  await page.close();
}

async function captureArt(browser) {
  const artScale = 2;
  const page = await browser.newPage({ viewport: { width: 1440, height: 920 }, deviceScaleFactor: artScale });
  await page.goto(pathToFileURL(path.resolve(prototype)).href);
  const sheets = await page.evaluate(() => {
    const items = SHOWS.flatMap(show => [
      [show.id + '-portrait', art(show), 300, 420],
      [show.id + '-portrait-clean', art(show, false, {noTitle:1}), 300, 420],
      [show.id + '-portrait-clean-no-figure', art(show, false, {noTitle:1, noFigure:1}), 300, 420],
      [show.id + '-land', art(show, true, {seed:2}), 480, 270],
      [show.id + '-land-clean', art(show, true, {noTitle:1, seed:5}), 480, 270],
      [show.id + '-land-clean-seed2', art(show, true, {noTitle:1, seed:2}), 480, 270],
    ]);
    FOLDERS.forEach((folder, index) => folder.files.forEach((file, item) => {
      items.push(['local-' + index + '-' + item, lart(index, item), 480, 270]);
    }));
    return Array.from({length: Math.ceil(items.length / 12)}, (_, i) => items.slice(i * 12, i * 12 + 12));
  });
  for (const [index, items] of sheets.entries()) {
    await page.setContent('<body style="margin:0"><main style="display:grid;width:1440px;grid-template-columns:repeat(3,480px);grid-auto-rows:420px">' +
      items.map(([, markup, width, height]) => '<div style="width:' + width + 'px;height:' + height + 'px">' + markup + '</div>').join('') + '</main></body>');
    await page.locator('main').screenshot({path:path.join(output, 'art', 'sheet-' + index + '.png')});
  }
  await fs.writeFile(path.join(output, 'art', 'sheets.json'), JSON.stringify({
    scale: artScale,
    sheets: sheets.map(items => items.map(([name, , width, height]) => [name, width, height]))
  }));
  await page.close();

  const hero = await browser.newPage({ viewport:{width:1104,height:360}, deviceScaleFactor:2 });
  await hero.goto(pathToFileURL(path.resolve(prototype)).href);
  const artwork = await hero.evaluate(() => HERO.map(show => [show.id, art(show, true, {noTitle:1, seed:5})]));
  for (const [id, markup] of artwork) {
    await hero.setContent('<body style="margin:0"><style>svg{width:100%;height:360px;display:block}</style>' + markup);
    await hero.screenshot({path:path.join(output, 'art', id + '-land-clean-hero.png')});
  }
  await hero.close();
}

async function main() {
  if (!prototype || !output) throw new Error('Usage: node prototype.cjs PROTOTYPE OUTPUT');
  await Promise.all(['art', 'prototype'].map(dir => fs.mkdir(path.join(output, dir), {recursive:true})));
  const browser = await chromium.launch({headless:true, executablePath:edge});
  try {
    if (!process.env.YINGXIA_VISUAL_CASE && !process.env.YINGXIA_VISUAL_REUSE_ART) await captureArt(browser);
    if (!process.env.YINGXIA_VISUAL_ART_ONLY) await captureCases(browser);
  } finally {
    await browser.close();
  }
}

main().catch(error => { console.error(error); process.exitCode = 1; });
