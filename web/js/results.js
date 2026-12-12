import { $ } from './form.js';

const phases = {
  1: '请求头', 2: '请求体', 3: '响应头', 4: '响应体', 5: '日志',
};
const phaseStates = { completed: '已完成', interrupted: '已中断', skipped: '已跳过', error: '错误' };
const outcomes = {
  allowed: ['good', '请求放行', '规则引擎未阻断此模拟请求。'],
  blocked: ['error', '请求被拦截', '规则引擎中断了此模拟请求。'],
  detection_only: ['warn', '仅检测', '引擎记录规则命中，但不执行阻断。'],
  engine_off: ['neutral', '引擎已关闭', '本次评估未执行 WAF 规则。'],
};

const timeFormat = new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 3, useGrouping: false });
const ms = (value) => Number.isFinite(value) ? `${timeFormat.format(value)} ms` : '—';
const array = (value) => Array.isArray(value) ? value : [];
const string = (value, fallback = '—') => value === null || value === undefined || value === '' ? fallback : String(value);

function node(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (text !== undefined) element.textContent = text;
  return element;
}

function badge(text, status) {
  const element = node('span', 'badge', text);
  if (status) element.dataset.status = status;
  return element;
}

function list(panel, entries, render, empty) {
  if (entries.length === 0) {
    panel.replaceChildren(node('p', 'empty-text', empty));
    return;
  }
  const wrapper = node('div', 'detail-list');
  for (const entry of entries) wrapper.append(render(entry));
  panel.replaceChildren(wrapper);
}

function renderRule(rule) {
  const details = node('details', 'detail-item');
  const summary = node('summary');
  summary.append(badge(`#${string(rule.id)}`), node('strong', '', string(rule.message, '未提供规则消息')));
  if (rule.severity) summary.append(badge(rule.severity));
  details.append(summary);
  const metadata = node('div', 'detail-meta');
  if (rule.phase != null) metadata.append(node('span', '', `阶段 ${rule.phase} ${phases[rule.phase] ?? ''}`.trim()));
  if (rule.file) metadata.append(node('span', '', rule.line ? `${rule.file}:${rule.line}` : rule.file));
  for (const tag of array(rule.tags)) metadata.append(badge(tag));
  details.append(metadata);
  for (const match of array(rule.matches)) {
    const variable = string(match.variable);
    const key = match.key ? `:${match.key}` : '';
    details.append(node('code', '', `${variable}${key} = ${string(match.value, '（空）')}`));
  }
  return details;
}

function renderPhase(phase) {
  const item = node('div', 'detail-item');
  const label = phases[phase.phase] ?? phase.name ?? '未命名阶段';
  item.append(node('strong', '', `${string(phase.phase)} · ${label}`));
  const meta = node('div', 'detail-meta');
  meta.append(badge(phaseStates[phase.status] ?? string(phase.status), phase.status));
  if (phase.name && phase.name !== label) meta.append(node('span', '', phase.name));
  if (phase.durationMs != null) meta.append(node('span', '', ms(phase.durationMs)));
  item.append(meta);
  if (phase.reason) item.append(node('p', '', phase.reason));
  return item;
}

function renderLog(log) {
  const item = node('div', 'detail-item');
  const level = string(log.level, 'INFO');
  item.append(badge(level, level.toLowerCase()), node('p', '', string(log.message, '（空）')));
  return item;
}

function renderInterruption(interruption) {
  const target = $('interruption');
  target.replaceChildren();
  target.hidden = !interruption;
  if (!interruption) return;
  const details = [
    ['中断阶段', interruption.phase], ['规则 ID', interruption.ruleId], ['HTTP 状态', interruption.status],
    ['动作', interruption.action], ['数据', interruption.data],
  ];
  for (const [label, value] of details) {
    if (value === undefined || value === null || value === '') continue;
    target.append(node('dt', '', label), node('dd', '', value));
  }
}

export function setVersions(versions) {
  if (!versions) return;
  $('version-coraza').textContent = string(versions.coraza);
  $('version-crs').textContent = string(versions.crs);
}

export function setValidation(message, tone = 'neutral') {
  const status = $('validation-status');
  status.textContent = message;
  status.dataset.tone = tone;
}

export function markPreviewStale() {
  const hasPrevious = !$('copy-config').disabled;
  $('preview-stale').hidden = !hasPrevious;
  $('preview-error').hidden = true;
  if (!hasPrevious) $('config-preview').textContent = '等待编译当前配置…';
}

export function renderValidation(payload) {
  const config = payload.config;
  const directives = typeof config?.directives === 'string' ? config.directives : '';
  const valid = config?.valid === true;
  const error = valid ? '' : (config?.error || payload.error || '配置未通过编译。');
  $('preview-error').textContent = error;
  $('preview-error').hidden = !error;
  $('preview-stale').hidden = true;
  $('config-preview').textContent = directives || (valid ? '（无指令）' : '暂无最终配置。');
  $('line-count').textContent = directives ? `${directives.replace(/\n$/, '').split('\n').length} 行` : '—';
  $('copy-config').disabled = !directives;
  setValidation(valid ? `编译通过${payload.timing?.compileMs != null ? ` · ${ms(payload.timing.compileMs)}` : ''}` : '配置验证失败，见最终配置', valid ? 'good' : 'error');
  setVersions(payload.versions);
}

export function setBanner(tone, label, description) {
  $('result-banner').dataset.tone = tone;
  $('result-label').textContent = label;
  $('result-description').textContent = description;
}

export function renderResult(payload) {
  const entry = outcomes[payload.outcome];
  if (entry) {
    const [tone, label, description] = entry;
    setBanner(tone, label, `${description}${payload.engineMode ? ` 引擎模式：${payload.engineMode}` : ''}`);
  } else {
    const invalid = payload.config?.valid === false;
    setBanner('error', invalid ? '配置无效' : '评估失败', payload.error || payload.config?.error || '未返回可识别的评估结果。');
  }
  const { inbound, threshold } = payload.scores ?? {};
  $('score').textContent = inbound != null || threshold != null ? `${string(inbound)} / ${string(threshold)}` : '—';
  $('compile-time').textContent = ms(payload.timing?.compileMs);
  $('execute-time').textContent = ms(payload.timing?.executeMs);
  renderInterruption(payload.interruption);

  const rules = array(payload.rules);
  $('rules-count').textContent = rules.length;
  list($('panel-rules'), rules, renderRule, '没有命中规则。');
  list($('panel-phases'), array(payload.phases), renderPhase, '本次响应未提供阶段记录。');
  list($('panel-logs'), array(payload.logs), renderLog, '本次响应未提供日志。');
  $('result-json').textContent = JSON.stringify(payload, null, 2);
  $('copy-json').disabled = false;
  $('download-json').disabled = false;
  setVersions(payload.versions);
}

export function initTabs() {
  const tabs = Array.from(document.querySelectorAll('.result-tabs [role="tab"]'));
  const select = (next) => {
    for (const tab of tabs) {
      const active = tab === next;
      tab.setAttribute('aria-selected', String(active));
      tab.tabIndex = active ? 0 : -1;
      $(tab.getAttribute('aria-controls')).hidden = !active;
    }
  };
  tabs.forEach((tab, i) => {
    tab.addEventListener('click', () => select(tab));
    tab.addEventListener('keydown', (event) => {
      let index;
      switch (event.key) {
        case 'Home': index = 0; break;
        case 'End': index = tabs.length - 1; break;
        case 'ArrowRight': index = (i + 1) % tabs.length; break;
        case 'ArrowLeft': index = (i - 1 + tabs.length) % tabs.length; break;
        default: return;
      }
      event.preventDefault();
      select(tabs[index]);
      tabs[index].focus();
    });
  });
}
