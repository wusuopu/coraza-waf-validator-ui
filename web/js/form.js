export const $ = (id) => document.getElementById(id);

export const form = $('lab-form');
const headers = $('headers');
const bodyEncoding = $('body-encoding');

const hints = {
  text: '按原样传入文本。需要时请在请求头中指定 Content-Type。',
  json: '原样传入 JSON，不检查格式。要让引擎解析正文，请按配置填写 Content-Type。',
  urlencoded: '输入已编码的键值对，例如 name=demo&view=compact。',
  base64: '输入 Base64 文本，后端解码后向引擎传入原始字节。',
};

const fallback = {
  config: {
    mode: 'crs', directives: 'SecRuleEngine On', crsEnabled: true, engineMode: 'On',
    paranoiaLevel: 1, inboundThreshold: 5, before: '', after: '',
  },
  request: {
    method: 'GET', uri: '/', protocol: 'HTTP/1.1', clientIp: '192.0.2.10', clientPort: 12345,
    serverIp: '192.0.2.20', serverPort: 80, headers: [], body: { encoding: 'none', content: '' },
  },
};

const configFields = {
  directives: 'directives', crsEnabled: 'crs-enabled', engineMode: 'engine-mode',
  paranoiaLevel: 'paranoia-level', inboundThreshold: 'inbound-threshold', before: 'before', after: 'after',
};
const requestFields = {
  method: 'method', uri: 'uri', protocol: 'protocol', clientIp: 'client-ip',
  clientPort: 'client-port', serverIp: 'server-ip', serverPort: 'server-port',
};
const editorUpdates = [];

function rowChanged() {
  headers.dispatchEvent(new Event('input', { bubbles: true }));
}

function numberRows() {
  Array.from(headers.children).forEach((row, i) => {
    const [name, value, remove] = row.children;
    name.setAttribute('aria-label', `请求头 ${i + 1} 名称`);
    value.setAttribute('aria-label', `请求头 ${i + 1} 值`);
    remove.setAttribute('aria-label', `删除请求头 ${i + 1}`);
  });
}

function addHeader({ name = '', value = '' } = {}) {
  const row = document.createElement('div');
  row.className = 'header-row';
  const keyInput = document.createElement('input');
  keyInput.placeholder = '名称';
  keyInput.value = name;
  keyInput.spellcheck = false;
  const valueInput = document.createElement('input');
  valueInput.placeholder = '值';
  valueInput.value = value;
  valueInput.spellcheck = false;
  const remove = document.createElement('button');
  remove.type = 'button';
  remove.className = 'button';
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('class', 'icon');
  svg.setAttribute('aria-hidden', 'true');
  const symbol = document.createElementNS(svg.namespaceURI, 'use');
  symbol.setAttribute('href', '#i-close');
  svg.append(symbol);
  remove.append(svg);
  remove.addEventListener('click', () => {
    const next = row.nextElementSibling || row.previousElementSibling;
    row.remove();
    numberRows();
    (next?.firstElementChild || $('add-header')).focus();
    rowChanged();
  });
  row.append(keyInput, valueInput, remove);
  headers.append(row);
  return keyInput;
}

function currentMode() {
  return form.elements.mode.value;
}

export function syncFields() {
  const preset = currentMode() === 'crs';
  const crsActive = preset && $('crs-enabled').checked;
  $('preset-fields').hidden = !preset;
  $('custom-fields').hidden = preset;
  $('inbound-threshold').disabled = !crsActive;
  $('paranoia-level').disabled = !crsActive;
  const encoding = bodyEncoding.value;
  $('body-field').hidden = encoding === 'none';
  $('body-hint').textContent = hints[encoding] ?? '';
}

function readFields(shape) {
  return Object.fromEntries(Object.entries(shape).map(([key, id]) => {
    const input = $(id);
    return [key, input.type === 'checkbox' ? input.checked : (input.type === 'number' || key === 'paranoiaLevel') ? Number(input.value) : input.value];
  }));
}

export function readConfig() {
  return { mode: currentMode(), ...readFields(configFields) };
}

export function readRequest() {
  const encoding = bodyEncoding.value;
  return {
    ...readFields(requestFields),
    headers: Array.from(headers.children, ({ children: [name, value] }) => ({ name: name.value, value: value.value }))
      .filter(({ name, value }) => name !== '' || value !== ''),
    body: { encoding, content: encoding === 'none' ? '' : $('body-content').value },
  };
}

export function checkConfig(report = false) {
  if (currentMode() !== 'crs' || !$('crs-enabled').checked) return true;
  return report ? $('inbound-threshold').reportValidity() : $('inbound-threshold').checkValidity();
}

export function checkRequest() {
  for (const id of ['method', 'uri', 'protocol', 'client-port', 'server-port']) {
    const field = $(id);
    if (!field.validity.valid) {
      const detail = field.closest('details');
      if (detail) detail.open = true;
      return field.reportValidity();
    }
  }
  for (const { children: [name, value] } of headers.children) {
    if (!name.value.trim() && value.value !== '') {
      name.setCustomValidity('请填写请求头名称。');
      name.reportValidity();
      name.setCustomValidity('');
      return false;
    }
  }
  return true;
}

function writeFields(shape, values) {
  for (const [key, id] of Object.entries(shape)) {
    const field = $(id);
    if (field.type === 'checkbox') field.checked = values[key];
    else field.value = values[key];
  }
}

function isRecord(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

// Apply defaults to omitted fields while still rejecting mistyped import data.
function checkedFields(source, template, path) {
  if (!isRecord(source)) throw new Error(`${path} 必须是对象。`);
  return Object.fromEntries(Object.entries(template).map(([key, defaultValue]) => {
    const value = Object.hasOwn(source, key) ? source[key] : defaultValue;
    if (typeof value !== typeof defaultValue || (typeof value === 'number' && !Number.isSafeInteger(value))) {
      throw new Error(`${path}.${key} 的类型无效。`);
    }
    return [key, value];
  }));
}

export function readSnapshot(data) {
  if (!isRecord(data) || !isRecord(data.config) || !isRecord(data.request)) {
    throw new Error('JSON 必须包含 config 和 request 对象。');
  }
  const config = checkedFields(data.config, fallback.config, 'config');
  const request = checkedFields(data.request, fallback.request, 'request');
  request.body = checkedFields(data.request.body ?? fallback.request.body, fallback.request.body, 'request.body');
  const sourceHeaders = data.request.headers ?? [];
  if (!Array.isArray(sourceHeaders)) throw new Error('request.headers 必须是数组。');
  request.headers = sourceHeaders.map((header, i) => checkedFields(header, { name: '', value: '' }, `request.headers[${i}]`));
  if (!['crs', 'custom'].includes(config.mode)) throw new Error('config.mode 无效。');
  if (!['On', 'DetectionOnly', 'Off'].includes(config.engineMode)) throw new Error('config.engineMode 无效。');
  if (![1, 2, 3, 4].includes(config.paranoiaLevel)) throw new Error('config.paranoiaLevel 应为 1–4。');
  if (config.mode === 'crs' && config.crsEnabled && config.inboundThreshold < 1) throw new Error('config.inboundThreshold 应为正整数。');
  if (!['none', ...Object.keys(hints)].includes(request.body.encoding)) throw new Error('request.body.encoding 无效。');
  return { config, request };
}

export function writeSnapshot({ config, request } = fallback) {
  form.elements.mode.value = config.mode;
  writeFields(configFields, config);
  writeFields(requestFields, request);
  $('before').closest('details').open = Boolean(config.before);
  $('after').closest('details').open = Boolean(config.after);
  bodyEncoding.value = request.body.encoding;
  $('body-content').value = request.body.content;
  headers.replaceChildren();
  (request.headers.length ? request.headers : [{}]).forEach(addHeader);
  numberRows();
  syncFields();
  editorUpdates.forEach((update) => update());
}

export function initForm() {
  $('add-header').addEventListener('click', () => {
    addHeader().focus();
    numberRows();
    rowChanged();
  });
  for (const editor of document.querySelectorAll('[data-editor]')) {
    const textarea = editor.querySelector('textarea');
    const gutter = editor.querySelector('.gutter');
    let useNativeTab = false;
    let lastLineCount = 0;
    const align = () => { gutter.scrollTop = textarea.scrollTop; };
    const update = () => {
      const count = textarea.value.split('\n').length;
      if (count !== lastLineCount) {
        gutter.textContent = Array.from({ length: count }, (_, i) => i + 1).join('\n');
        lastLineCount = count;
      }
      align();
    };
    textarea.addEventListener('scroll', align);
    textarea.addEventListener('input', update);
    textarea.addEventListener('blur', () => { useNativeTab = false; });
    textarea.addEventListener('keydown', (event) => {
      if (event.key === 'Escape') {
        useNativeTab = true;
        return;
      }
      if (event.key !== 'Tab' || event.shiftKey || event.ctrlKey || event.metaKey || event.altKey) return;
      if (useNativeTab) { useNativeTab = false; return; }
      event.preventDefault();
      textarea.setRangeText('  ', textarea.selectionStart, textarea.selectionEnd, 'end');
      textarea.dispatchEvent(new Event('input', { bubbles: true }));
    });
    editorUpdates.push(update);
  }
}
