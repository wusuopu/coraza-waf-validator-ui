import { loadMeta, loadExamples, validateConfig, evaluateRequest } from './api.js';
import { $, form, initForm, syncFields, readConfig, readRequest, checkConfig, checkRequest, readSnapshot, writeSnapshot } from './form.js';
import { initTabs, markPreviewStale, renderResult, renderValidation, setBanner, setValidation, setVersions } from './results.js';

let edits = 0;
let configEdits = 0;
let lastResultEdits = null;
let validationTimer;
let validationController;
let noticeTimer;
let running = false;

function notify(message, tone = 'good') {
  const notice = $('notice');
  clearTimeout(noticeTimer);
  notice.dataset.tone = tone;
  notice.hidden = false;
  notice.textContent = message;
  noticeTimer = setTimeout(() => { notice.hidden = true; }, tone === 'error' ? 8500 : 3500);
}

function cancelValidation() {
  clearTimeout(validationTimer);
  validationController?.abort();
  validationController = null;
}

async function validate(report = false) {
  cancelValidation();
  markPreviewStale();
  if (!checkConfig(report)) {
    setValidation('入站阈值需要填写正整数。', 'error');
    return;
  }
  const controller = new AbortController();
  validationController = controller;
  setValidation('正在编译配置…');
  try {
    const result = await validateConfig(readConfig(), controller.signal);
    if (!controller.signal.aborted) renderValidation(result);
  } catch (error) {
    if (!controller.signal.aborted) setValidation(`验证请求失败：${error.message}`, 'error');
  } finally {
    if (validationController === controller) validationController = null;
  }
}

function queueValidation(delay = 550) {
  cancelValidation();
  markPreviewStale();
  if (!checkConfig()) {
    setValidation('入站阈值需要填写正整数。', 'error');
    return;
  }
  setValidation('等待编译…');
  validationTimer = setTimeout(validate, delay);
}

function updateStaleness() {
  $('stale-result').hidden = lastResultEdits === null || (lastResultEdits === edits && !running);
  $('stale-result').textContent = running ? '下方保留上一次评估详情。' : '输入已更新，下方仍显示上一次评估。';
}

function changed(configChanged) {
  edits++;
  if (configChanged) {
    configEdits++;
    queueValidation();
  }
  updateStaleness();
}

function applySnapshot(data, message) {
  writeSnapshot(readSnapshot(data));
  changed(true);
  notify(message);
}

function renderExamples(examples) {
  if (!Array.isArray(examples)) throw new Error(examples?.error || '示例数据格式无效。');
  const list = $('example-list');
  list.replaceChildren();
  if (!examples.length) {
    list.textContent = '暂无示例。';
    return;
  }
  for (const example of examples) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'example-item';
    const title = document.createElement('strong');
    title.textContent = example.label || example.id || '未命名示例';
    const description = document.createElement('span');
    description.textContent = example.description || '';
    button.append(title, description);
    button.addEventListener('click', () => {
      const menu = $('example-menu');
      try {
        applySnapshot(example, `已加载示例：${title.textContent}`);
        menu.open = false;
        menu.querySelector('summary').focus();
      } catch (error) {
        notify(`无法加载示例：${error.message}`, 'error');
      }
    });
    list.append(button);
  }
}

function setRunning(value) {
  running = value;
  const run = $('evaluate');
  run.disabled = value;
  run.querySelector('span').textContent = value ? '评估中…' : '运行评估';
}

async function runEvaluation(event) {
  event.preventDefault();
  if (running || !checkConfig(true) || !checkRequest()) return;
  const startEdits = edits;
  const startConfigEdits = configEdits;
  const config = readConfig();
  const request = readRequest();
  cancelValidation();
  setRunning(true);
  setBanner('neutral', '正在评估…', '正在编译配置并模拟 HTTP 请求。');
  updateStaleness();
  const result = $('result');
  const position = result.getBoundingClientRect();
  if (position.top < 0 || position.top > window.innerHeight - 120) result.scrollIntoView({ block: 'start' });
  result.focus({ preventScroll: true });
  try {
    const payload = await evaluateRequest(config, request);
    renderResult(payload);
    if (startConfigEdits === configEdits) {
      if (payload.config) renderValidation(payload);
      else queueValidation(0);
    }
  } catch (error) {
    renderResult({ error: error.message });
    if (startConfigEdits === configEdits) queueValidation(0);
  } finally {
    setRunning(false);
    lastResultEdits = startEdits;
    updateStaleness();
  }
}

async function copyText(text, label) {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
    } else {
      const input = document.createElement('textarea');
      input.value = text;
      input.className = 'sr-only';
      input.readOnly = true;
      const focused = document.activeElement;
      document.body.append(input);
      input.select();
      let copied;
      try { copied = document.execCommand('copy'); }
      finally { input.remove(); focused?.focus(); }
      if (!copied) throw new Error('剪贴板不可用。');
    }
    notify(`已复制${label}。`);
  } catch {
    notify('无法访问剪贴板，可选择文本并手动复制。', 'error');
  }
}

function downloadJSON(filename, text) {
  const url = URL.createObjectURL(new Blob([`${text}\n`], { type: 'application/json' }));
  const download = document.createElement('a');
  download.href = url;
  download.download = filename;
  document.body.append(download);
  download.click();
  download.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function exportScenario() {
  if (!checkConfig(true) || !checkRequest()) return;
  const text = JSON.stringify({ config: readConfig(), request: readRequest() }, null, 2);
  downloadJSON('coraza-scenario.json', text);
}

initForm();
initTabs();
writeSnapshot();

form.addEventListener('input', (event) => {
  syncFields();
  changed($('config').contains(event.target));
});
form.addEventListener('submit', runEvaluation);
$('validate').addEventListener('click', () => validate(true));
$('copy-config').addEventListener('click', () => copyText($('config-preview').textContent, '配置'));
$('copy-json').addEventListener('click', () => copyText($('result-json').textContent, '响应 JSON'));
$('download-json').addEventListener('click', () => downloadJSON('coraza-result.json', $('result-json').textContent));
$('import').addEventListener('click', () => $('import-file').click());
$('export').addEventListener('click', exportScenario);
$('import-file').addEventListener('change', async (event) => {
  const file = event.target.files[0];
  event.target.value = '';
  if (!file) return;
  try {
    const raw = await file.text();
    let data;
    try { data = JSON.parse(raw); }
    catch { throw new Error('文件不是有效的 JSON。'); }
    applySnapshot(data, '已导入 JSON 场景。');
  } catch (error) {
    notify(`导入失败：${error.message}`, 'error');
  }
});

const menu = $('example-menu');
document.addEventListener('click', (event) => {
  if (menu.open && !menu.contains(event.target)) menu.open = false;
});
menu.addEventListener('keydown', (event) => {
  if (event.key === 'Escape' && menu.open) {
    menu.open = false;
    menu.querySelector('summary').focus();
  }
});

loadMeta().then((meta) => {
  if (meta.error) throw new Error(meta.error);
  setVersions(meta.versions);
  const defaults = readSnapshot(meta.defaults);
  if (configEdits === 0 && lastResultEdits === null && !running) {
    if (edits === 0) writeSnapshot(defaults);
    queueValidation(0);
  }
}).catch((error) => {
  notify(`未能加载后端默认值：${error.message}`, 'error');
  if (configEdits === 0 && lastResultEdits === null && !running) queueValidation(0);
});

loadExamples().then(renderExamples).catch((error) => {
  $('example-list').textContent = `无法加载示例：${error.message}`;
});
