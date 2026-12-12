async function getJSON(path, options) {
  const response = await fetch(path, {
    ...options,
    headers: { Accept: 'application/json', ...options?.headers },
  });
  const payload = await response.json().catch(() => null);
  if (!payload || typeof payload !== 'object') {
    throw new Error(`服务未返回有效 JSON（HTTP ${response.status}）。`);
  }
  // A rejected compilation can still include directives, timings, and versions.
  if (!response.ok && !payload.config && typeof payload.error !== 'string') {
    throw new Error(`请求失败（HTTP ${response.status}）。`);
  }
  return payload;
}

function post(path, data, signal) {
  return getJSON(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
    signal,
  });
}

export const loadMeta = () => getJSON('/api/meta');
export const loadExamples = () => getJSON('/api/examples');
export const validateConfig = (config, signal) => post('/api/validate', { config }, signal);
export const evaluateRequest = (config, request) => post('/api/evaluate', { config, request });
