// 使用本机 Chrome 无头模式通过 CDP 抓取系统真实界面截图
// 运行：node scripts/capture_screenshots.js
const { spawn } = require('child_process');
const fs = require('fs');
const path = require('path');
const os = require('os');

const BASE = 'http://127.0.0.1:8080';
const OUT = path.join(__dirname, '..', 'screenshots');
const CHROME = 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe';
const PORT = 9333;
const PROFILE = path.join(os.tmpdir(), 'teatrace-cdp-profile');

fs.mkdirSync(OUT, { recursive: true });
const sleep = ms => new Promise(r => setTimeout(r, ms));

async function waitForEndpoint() {
  for (let i = 0; i < 50; i++) {
    try {
      const r = await fetch(`http://127.0.0.1:${PORT}/json/list`);
      if (r.ok) return await r.json();
    } catch (_) {}
    await sleep(200);
  }
  throw new Error('Chrome CDP 未就绪，请先启动服务 http://127.0.0.1:8080');
}

function connect(wsUrl) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(wsUrl);
    let id = 0;
    const pending = new Map();
    ws.onopen = () => resolve({
      send(method, params = {}) {
        return new Promise((res, rej) => {
          const i = ++id;
          pending.set(i, { res, rej });
          ws.send(JSON.stringify({ id: i, method, params }));
        });
      },
      close: () => ws.close(),
    });
    ws.onerror = reject;
    ws.onmessage = ev => {
      const m = JSON.parse(ev.data);
      if (m.id && pending.has(m.id)) {
        const p = pending.get(m.id);
        pending.delete(m.id);
        if (m.error) p.rej(new Error(m.error.message));
        else p.res(m.result);
      }
    };
  });
}

(async () => {
  const chrome = spawn(CHROME, [
    '--headless=new', '--disable-gpu', '--no-first-run', '--no-default-browser-check',
    '--hide-scrollbars', `--remote-debugging-port=${PORT}`, `--user-data-dir=${PROFILE}`,
    '--window-size=1440,900', 'about:blank',
  ], { stdio: 'ignore' });

  try {
    const targets = await waitForEndpoint();
    const page = targets.find(t => t.type === 'page');
    const cdp = await connect(page.webSocketDebuggerUrl);
    await cdp.send('Page.enable');
    await cdp.send('Runtime.enable');
    await cdp.send('Emulation.setDeviceMetricsOverride', {
      width: 1440, height: 900, deviceScaleFactor: 1, mobile: false,
    });

    const evalJs = async expr => {
      const r = await cdp.send('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true });
      if (r.exceptionDetails) throw new Error(r.exceptionDetails.text);
      return r.result && r.result.value;
    };
    const shot = async name => {
      await sleep(500);
      const { data } = await cdp.send('Page.captureScreenshot', { format: 'png', fromSurface: true });
      const file = path.join(OUT, name);
      fs.writeFileSync(file, Buffer.from(data, 'base64'));
      console.log('已保存', file);
    };

    await cdp.send('Page.navigate', { url: BASE });
    await sleep(1000);
    await evalJs('localStorage.clear()');
    await cdp.send('Page.reload', { ignoreCache: true });
    await sleep(1200);
    await shot('01-登录与自助注册.png');

    // 以管理员身份登录（只读监督角色）
    const logged = await evalJs(`(async()=>{
      const r = await fetch('/api/login',{method:'POST',headers:{'Content-Type':'application/json'},
        body:JSON.stringify({username:'admin',password:'123456'})});
      const d = await r.json();
      localStorage.setItem('teatrace_token', d.data.token);
      return d.ok;
    })()`);
    if (!logged) throw new Error('登录失败');
    await cdp.send('Page.reload', { ignoreCache: true });
    await sleep(1600);

    const pages = [
      ['overview', '02-系统概览.png'],
      ['lands', '03-茶园源头管控与集体审核.png'],
      ['batches', '04-批次与上链存证.png'],
      ['entry', '05-全流程数据录入.png'],
      ['verify', '06-溯源真伪核验.png'],
      ['chain', '07-联盟链账本.png'],
      ['admin', '08-公共监督与审核.png'],
    ];
    const DEMO_BATCH = 'XY-BATCH-20260418-A1B2C3';
    for (const [p, name] of pages) {
      await evalJs(`document.querySelector('[data-page="${p}"]').click()`);
      await sleep(700);
      if (p === 'entry') {
        await evalJs(`(()=>{const s=document.getElementById('entryBatch');s.value='${DEMO_BATCH}';s.dispatchEvent(new Event('change'));})()`);
        await sleep(500);
      }
      if (p === 'verify') {
        await evalJs(`(()=>{document.getElementById('verifyBatch').value='${DEMO_BATCH}';document.getElementById('btnVerify').click();})()`);
        await sleep(700);
      }
      await shot(name);
    }

    // 消费者扫码溯源页（免登录）
    await cdp.send('Page.navigate', { url: BASE + '/trace/demo-mingqian-a1b2c3' });
    await sleep(1200);
    await shot('09-消费者扫码溯源.png');

    cdp.close();
    console.log('全部截图完成');
  } finally {
    chrome.kill('SIGKILL');
  }
})().catch(e => { console.error(e); process.exit(1); });
