// The preview is self-contained. All rows below are illustrative examples.
const glyphs = {
  connections: '<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v14a8 3 0 0 0 16 0V5M4 12a8 3 0 0 0 16 0"/>',
  clients: '<path d="M6 3v4m4-4v4M4 7h8v2a4 4 0 0 1-8 0zM8 13v4a4 4 0 0 0 8 0v-4m-4 0h8v-2a4 4 0 0 0-8 0zm2 0v2m4-2v2"/>',
  activity: '<path d="M3 4v5h5M3.3 9A9 9 0 1 1 4 16m8-9v5l3 2"/>',
  shield: '<path d="M12 2 4 5v6c0 5 3 8.5 8 11 5-2.5 8-6 8-11V5zM9 12l2 2 4-5"/>',
  check: '<circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/>',
  terminal: '<path d="m5 5 7 7-7 7m8 0h7"/>',
  monitor: '<rect x="3" y="4" width="18" height="13" rx="2"/><path d="M12 17v4m-4 0h8"/>',
  code: '<path d="m7 7-5 5 5 5m10-10 5 5-5 5M14 4l-4 16"/>',
  file: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8Zm0 0v6h6M10 12l-2 2 2 2m4-4 2 2-2 2"/>',
}

function icon(name) {
  return `<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor"
    stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${glyphs[name]}</svg>`
}

function connections(t, names) {
  const rows = [
    ['MySQL', 'orders.example:3306 / orders', 'ok', t('AI 只读', 'AI read only')],
    ['PostgreSQL', 'analytics.example:5432 / metrics', 'ok', t('AI 只读', 'AI read only')],
    ['MySQL', 'staging.example:3306 / stock', 'write', t('AI 读写', 'AI read/write')],
    ['PostgreSQL', '127.0.0.1:5432 / sandbox', 'off', t('AI 未授权', 'AI blocked')],
  ]
  return `<div class="dbp-count">${t('共 4 个连接 · 已授权 3 个', '4 total · 3 shared with AI')}</div>
    ${rows.map(([engine, address, state, access], i) => `
      <div class="dbp-row">
        <span class="dbp-icon ${engine === 'MySQL' ? 'dbp-mysql' : 'dbp-pg'}">${icon('connections')}</span>
        <strong>${names[i]}${i === 0 ? '<small>SSH</small>' : ''}</strong>
        <span class="dbp-address">${engine} · ${address}</span>
        <span class="dbp-state dbp-${state}">${access}</span>
      </div>`).join('')}`
}

function clients(t) {
  const apps = [['terminal', 'Codex'], ['monitor', 'Claude Desktop'], ['code', 'Cursor'], ['file', 'Qwen Code']]
  return `<div class="dbp-client-head">
      <strong>${t('一键配置', 'Quick setup')}</strong>
      <span class="dbp-ok">${icon('check')}${t('本地 MCP 可用', 'Local MCP ready')}</span>
    </div>
    ${apps.map(([glyph, name], i) => `
      <div class="dbp-row dbp-client">
        <span class="dbp-icon">${icon(glyph)}</span><strong>${name}</strong>
        <span class="dbp-state ${i < 2 ? 'dbp-ok' : ''}">${i < 2 ? t('已配置', 'Configured') : t('未配置', 'Not configured')}</span>
      </div>`).join('')}
    <div class="dbp-manual"><strong>${t('手动接入', 'Manual setup')}</strong>
      ${t('豆包工作 · 千问办公', 'Doubao Work · QwenWork')} · DeepSeek Harness</div>`
}

function activity(t, names) {
  const labels = t(['时间', '连接', '操作', '结果', '行数', '耗时'],
    ['Time', 'Connection', 'Operation', 'Result', 'Rows', 'Duration'])
  const rows = [
    ['10:42:16', 0, t('执行 SQL', 'Run SQL'), 24, 37],
    ['10:42:11', 0, t('查看表结构', 'Describe table'), 12, 16],
    ['10:42:08', 0, t('查看数据表', 'List tables'), 18, 23],
    ['10:37:24', 1, t('分析执行计划', 'Explain query'), 7, 15],
    ['10:37:01', 1, t('执行 SQL', 'Run SQL'), 50, 42],
    ['10:35:12', 2, t('查看数据库', 'List databases'), 3, 11],
    ['10:35:09', 2, t('测试连接', 'Test connection'), 0, 32],
  ]
  return `<table><thead><tr>${labels.map(label => `<th>${label}</th>`).join('')}</tr></thead>
    <tbody>${rows.map(([time, db, action, count, duration]) => `
      <tr><td>${time}</td><td>${names[db]}</td><td>${action}</td>
        <td><span class="dbp-ok">${icon('check')}${t('成功', 'Success')}</span></td>
        <td>${count}</td><td>${duration} ms</td></tr>`).join('')}</tbody></table>`
}

export function renderPreview(root, lang, page) {
  const t = (zh, en) => lang === 'en' ? en : zh
  const pages = {
    connections: [t('数据库连接', 'Connections'), t('管理 MySQL 和 PostgreSQL 连接，设置 AI 访问权限。',
      'Manage MySQL and PostgreSQL connections and AI access.'), connections],
    clients: [t('AI 接入', 'AI clients'), t('通过本地 MCP 服务访问已授权的连接。',
      'Connect AI clients to the local MCP server.'), clients],
    activity: [t('操作记录', 'Activity'), t('查看近期的数据库操作及执行结果。',
      'Review recent database operations and their results.'), activity],
  }
  const names = t(['订单中心', '产品分析', '库存测试', '本地开发'], ['Orders', 'Analytics', 'Stock QA', 'Local dev'])
  const [title, hint, content] = pages[page]
  const refocus = root.contains(document.activeElement)
  root.innerHTML = `
    <div class="db-preview" lang="${t('zh-CN', 'en')}">
      <div class="dbp-title" aria-hidden="true"><span></span>DB Bridge</div>
      <div class="dbp-window">
        <div class="dbp-sidebar">
          <div class="dbp-brand"><img src="./assets/logo.svg" width="28" height="28" alt="">DB Bridge</div>
          <div class="dbp-nav" role="group" aria-label="${t('应用预览', 'App preview')}">
            ${Object.entries(pages).map(([id, [label]]) => `
              <button type="button" data-page="${id}" aria-pressed="${page === id}">${icon(id)}${label}</button>`).join('')}
          </div>
          <div class="dbp-credentials">${icon('shield')}
            <div><strong>${t('系统凭据保护', 'Credential store')}</strong>
              <div>${t('密码由操作系统保管', 'Managed by your OS')}</div>
            </div>
          </div>
        </div>
        <div class="dbp-main">
          <div class="dbp-heading"><strong>${title}</strong><div>${hint}</div></div>
          ${content(t, names)}
        </div>
      </div>
    </div>`
  root.querySelectorAll('.dbp-nav button').forEach(button => {
    button.addEventListener('click', () => {
      root.dispatchEvent(new CustomEvent('preview-select', { detail: button.dataset.page }))
    })
  })
  if (refocus) root.querySelector('[aria-pressed="true"]').focus({ preventScroll: true })
}
