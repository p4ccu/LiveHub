import Foundation
import Vapor

struct AdminStatusResponse: Content, Sendable {
    let status: String
    let hostname: String
    let port: Int
    let saveDirectory: String
    let maxConcurrentTasks: Int
    let downloadTimeout: Double
    let maxDownloadMB: Int
    let taskCount: Int
    let version: String
}

struct AdminLogEntry: Content, Sendable {
    let id: String
    let timestamp: Double
    let level: String
    let message: String
}

struct AdminLogsResponse: Content, Sendable {
    let entries: [AdminLogEntry]
}

struct AdminTaskItem: Content, Sendable {
    let taskID: String
    let status: String
    let message: String
    let updatedAt: Double

    enum CodingKeys: String, CodingKey {
        case taskID = "task_id"
        case status
        case message
        case updatedAt = "updated_at"
    }
}

struct AdminTasksResponse: Content, Sendable {
    let tasks: [AdminTaskItem]
}

struct AdminConfigResponse: Content, Sendable {
    let hostname: String
    let port: Int
    let saveDirectory: String
    let maxConcurrentTasks: Int
    let downloadTimeout: Double
    let maxDownloadMB: Int
    let authTokenSet: Bool
}

struct AdminConfigUpdate: Content, Sendable {
    let hostname: String
    let port: Int
    let authToken: String?
    let saveDirectory: String
    let maxConcurrentTasks: Int
    let downloadTimeout: Double
    let maxDownloadMB: Int
}

struct AdminConfigSaveResponse: Content, Sendable {
    let code: Int
    let message: String
    let port: Int
}

/// Self-contained admin page served by the macOS Vapor service at `/`.
/// It never embeds the service token; the browser stores the token only in
/// sessionStorage and sends it as a Bearer header to the secured admin API.
enum WebAdminPage {
    static func response() -> Response {
        let response = Response(status: .ok)
        response.headers.contentType = .html
        response.body = .init(string: html)
        return response
    }

    static let html = #"""
<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>LiveHub macOS 管理</title>
<style>
:root { color-scheme: light dark; --bg:#f4f6fb; --card:#ffffffcc; --text:#1c2434; --muted:#667085; --border:#d8deea; --accent:#2563eb; --ok:#15803d; --warn:#b45309; --bad:#b91c1c; }
@media (prefers-color-scheme: dark) { :root { --bg:#0f1420; --card:#161d2bcc; --text:#e6edf7; --muted:#98a4b8; --border:#2a3548; --accent:#60a5fa; --ok:#4ade80; --warn:#fbbf24; --bad:#f87171; } }
* { box-sizing: border-box; }
body { margin:0; font-family:-apple-system,BlinkMacSystemFont,"SF Pro Text","PingFang SC",sans-serif; background:var(--bg); color:var(--text); }
header { display:flex; align-items:center; justify-content:space-between; gap:16px; padding:22px 26px 8px; }
h1 { margin:0; font-size:22px; letter-spacing:-.02em; }
h2 { margin:0 0 10px; font-size:15px; }
p { margin:4px 0 0; color:var(--muted); font-size:13px; }
main { padding:14px 26px 30px; display:flex; flex-direction:column; gap:14px; max-width:1240px; margin:0 auto; }
.card { background:var(--card); border:1px solid var(--border); border-radius:18px; padding:16px; box-shadow:0 8px 24px #00000010; backdrop-filter: blur(16px); }
.grid { display:grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap:14px; }
@media (max-width: 900px) { .grid { grid-template-columns: 1fr; } }
.badge { padding:6px 11px; border-radius:999px; background:#64748b22; font-size:12px; font-weight:650; color:var(--muted); }
.badge.ok { background:#16a34a22; color:var(--ok); }
.badge.bad { background:#dc262622; color:var(--bad); }
.row { display:flex; gap:8px; align-items:center; flex-wrap:wrap; margin-top:8px; }
input { width:100%; border:1px solid var(--border); border-radius:10px; padding:8px 10px; background:transparent; color:var(--text); font:inherit; font-size:13px; }
label { display:flex; flex-direction:column; gap:4px; font-size:12px; color:var(--muted); }
button { border:0; border-radius:10px; padding:8px 13px; background:var(--accent); color:#fff; font:inherit; font-size:13px; font-weight:600; cursor:pointer; }
button.secondary { background:transparent; color:var(--text); border:1px solid var(--border); }
button.small { padding:4px 9px; font-size:12px; }
.message { min-height:18px; margin-top:8px; font-size:12px; color:var(--muted); }
.message.error { color:var(--bad); }
.message.ok { color:var(--ok); }
.kv { display:grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap:8px 14px; }
.kv > div { display:flex; flex-direction:column; gap:2px; padding:8px 10px; border-radius:10px; background:#64748b10; min-width:0; }
.kv span { font-size:11px; color:var(--muted); }
.kv strong { font-size:12px; font-weight:600; overflow-wrap:anywhere; font-variant-numeric: tabular-nums; }
.form-grid { display:grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap:10px 12px; }
.form-grid .wide { grid-column: 1 / -1; }
.hint { font-size:11px; color:var(--muted); }
.card-head { display:flex; align-items:center; justify-content:space-between; gap:10px; margin-bottom:8px; }
.card-head h2 { margin:0; }
.logs-list { height:300px; overflow:auto; display:flex; flex-direction:column; gap:6px; padding-right:4px; }
.log-row { display:flex; gap:7px; align-items:flex-start; padding:6px 8px; border-radius:9px; background:#64748b0d; }
.log-dot { width:7px; height:7px; border-radius:50%; margin-top:5px; flex:0 0 auto; background:var(--accent); }
.log-row.warn .log-dot { background:var(--warn); }
.log-row.error .log-dot { background:var(--bad); }
.log-body { min-width:0; flex:1; }
.log-msg { font-family: ui-monospace,SFMono-Regular,Menlo,monospace; font-size:11px; white-space:pre-wrap; overflow-wrap:anywhere; }
.log-time { font-size:10px; color:var(--muted); margin-top:2px; }
.tasks-list { max-height:300px; overflow:auto; display:flex; flex-direction:column; gap:6px; }
.task-row { display:grid; grid-template-columns: 1.05fr .65fr 1.3fr .75fr; gap:8px; padding:7px 8px; border-radius:9px; background:#64748b0d; font-size:11px; align-items:center; }
.task-row.head { color:var(--muted); background:transparent; padding-top:0; font-weight:600; }
.task-row .status { font-weight:650; }
.task-row .status.succeeded { color:var(--ok); }
.task-row .status.failed { color:var(--bad); }
.task-row .status.running, .task-row .status.queued { color:var(--warn); }
.empty { color:var(--muted); font-size:12px; padding:10px 0; }
</style>
</head>
<body>
<header>
  <div><h1>LiveHub macOS 管理</h1><p>本机服务状态、配置、任务与日志</p></div>
  <span id="statusBadge" class="badge">未连接</span>
</header>
<main>
  <section class="card">
    <label>访问令牌（LIVEHUB_AUTH_TOKEN）<input id="token" type="password" placeholder="输入 Bearer Token" autocomplete="current-password"></label>
    <div class="row"><button id="connectBtn">连接并刷新</button><button id="forgetBtn" class="secondary">忘记令牌</button><span class="hint">令牌只保存在当前浏览器会话中</span></div>
    <div id="message" class="message"></div>
  </section>

  <section class="grid">
    <div class="card"><h2>服务状态</h2><div id="statusGrid" class="kv"><div class="empty">连接后显示状态</div></div></div>
    <div class="card">
      <h2>服务配置</h2>
      <div class="form-grid">
        <label>监听地址<input id="hostname" type="text"></label>
        <label>服务端口<input id="port" type="text" inputmode="numeric" autocomplete="off"></label>
        <label class="wide">保存目录<input id="saveDirectory" type="text"></label>
        <label>最大并发<input id="maxConcurrentTasks" type="text" inputmode="numeric"></label>
        <label>下载超时（秒）<input id="downloadTimeout" type="text" inputmode="decimal"></label>
        <label>单文件上限（MB）<input id="maxDownloadMB" type="text" inputmode="numeric"></label>
        <label class="wide">新访问令牌（留空保持不变）<input id="newToken" type="password" placeholder="可选"></label>
      </div>
      <div class="row"><button id="saveBtn">保存并重启服务</button><span class="hint">端口或令牌修改后需用新地址/令牌重新打开</span></div>
    </div>
  </section>

  <section class="grid">
    <div class="card">
      <div class="card-head"><h2>服务日志</h2><button id="logsRefresh" class="secondary small">刷新</button></div>
      <div id="logs" class="logs-list"><div class="empty">暂无日志</div></div>
    </div>
    <div class="card">
      <div class="card-head"><h2>最近任务</h2><button id="tasksRefresh" class="secondary small">刷新</button></div>
      <div id="tasks" class="tasks-list"><div class="empty">暂无任务</div></div>
    </div>
  </section>
</main>
<script>
(function () {
  var TOKEN_KEY = 'livehub_macos_admin_token';
  var timer = null;
  var busy = false;
  var lastConfig = null;
  var $ = function (id) { return document.getElementById(id); };
  var token = function () { return sessionStorage.getItem(TOKEN_KEY) || ''; };

  function setMessage(text, kind) {
    var el = $('message');
    el.textContent = text || '';
    el.className = 'message' + (kind ? ' ' + kind : '');
  }
  function escapeHtml(value) {
    return String(value == null ? '' : value)
      .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  }
  function formatTime(seconds) {
    var date = new Date(Number(seconds) * 1000);
    if (isNaN(date.getTime())) return '';
    return date.toLocaleTimeString();
  }
  function api(path, options) {
    options = options || {};
    var headers = new Headers(options.headers || {});
    headers.set('Authorization', 'Bearer ' + token());
    if (options.body) headers.set('Content-Type', 'application/json');
    return fetch(path, { method: options.method || 'GET', headers: headers, body: options.body })
      .then(function (res) {
        return res.text().then(function (text) {
          var data = null;
          try { data = text ? JSON.parse(text) : null; } catch (e) {}
          if (!res.ok) {
            throw new Error((data && (data.reason || data.message)) || text || ('HTTP ' + res.status));
          }
          return data;
        });
      });
  }
  function setBadge(ok, text) {
    var badge = $('statusBadge');
    badge.textContent = text;
    badge.className = 'badge ' + (ok ? 'ok' : 'bad');
  }
  function renderStatus(s) {
    setBadge(s.status === 'ok', s.status === 'ok' ? '运行中' : String(s.status));
    var rows = [
      ['状态', s.status === 'ok' ? '运行中' : s.status],
      ['服务地址', 'http://' + s.hostname + ':' + String(s.port)],
      ['监听地址', s.hostname],
      ['服务端口', String(s.port)],
      ['保存目录', s.saveDirectory],
      ['最大并发', String(s.maxConcurrentTasks)],
      ['下载超时', String(s.downloadTimeout) + ' 秒'],
      ['单文件上限', String(s.maxDownloadMB) + ' MB'],
      ['任务缓存', String(s.taskCount)],
      ['版本', s.version]
    ];
    $('statusGrid').innerHTML = rows.map(function (row) {
      return '<div><span>' + escapeHtml(row[0]) + '</span><strong>' + escapeHtml(row[1]) + '</strong></div>';
    }).join('');
  }
  function renderConfig(c) {
    lastConfig = c;
    $('hostname').value = c.hostname;
    $('port').value = String(c.port);
    $('saveDirectory').value = c.saveDirectory;
    $('maxConcurrentTasks').value = String(c.maxConcurrentTasks);
    $('downloadTimeout').value = String(c.downloadTimeout);
    $('maxDownloadMB').value = String(c.maxDownloadMB);
    $('newToken').value = '';
  }
  function renderLogs(entries) {
    var list = $('logs');
    if (!entries || !entries.length) {
      list.innerHTML = '<div class="empty">暂无日志</div>';
      return;
    }
    list.innerHTML = entries.map(function (entry) {
      var level = entry.level === 'error' ? 'error' : (entry.level === 'warn' ? 'warn' : 'info');
      return '<div class="log-row ' + level + '"><span class="log-dot"></span><div class="log-body">' +
        '<div class="log-msg">' + escapeHtml(entry.message) + '</div>' +
        '<div class="log-time">' + escapeHtml(formatTime(entry.timestamp)) + '</div></div></div>';
    }).join('');
    list.scrollTop = list.scrollHeight;
  }
  function renderTasks(tasks) {
    var list = $('tasks');
    if (!tasks || !tasks.length) {
      list.innerHTML = '<div class="empty">暂无任务</div>';
      return;
    }
    var rows = '<div class="task-row head"><span>任务 ID</span><span>状态</span><span>信息</span><span>更新时间</span></div>';
    rows += tasks.map(function (task) {
      return '<div class="task-row"><span>' + escapeHtml(task.task_id) + '</span>' +
        '<span class="status ' + escapeHtml(task.status) + '">' + escapeHtml(task.status) + '</span>' +
        '<span>' + escapeHtml(task.message) + '</span>' +
        '<span>' + escapeHtml(formatTime(task.updated_at)) + '</span></div>';
    }).join('');
    list.innerHTML = rows;
  }
  function refreshAll() {
    if (!token() || busy) return Promise.resolve();
    busy = true;
    return Promise.all([
      api('/api/v1/admin/status'),
      api('/api/v1/admin/config'),
      api('/api/v1/admin/logs?limit=200'),
      api('/api/v1/admin/tasks')
    ]).then(function (results) {
      renderStatus(results[0]);
      renderConfig(results[1]);
      renderLogs(results[2].entries);
      renderTasks(results[3].tasks);
      setMessage('已连接 · ' + new Date().toLocaleTimeString(), 'ok');
    }).catch(function (error) {
      setBadge(false, '连接失败');
      setMessage('请求失败：' + error.message, 'error');
    }).then(function () {
      busy = false;
    });
  }
  function startPolling() {
    if (timer) clearInterval(timer);
    timer = setInterval(refreshAll, 3000);
  }
  function stopPolling() {
    if (timer) clearInterval(timer);
    timer = null;
  }
  function readNumber(id, label) {
    var raw = $(id).value.replace(/,/g, '').trim();
    var value = Number(raw);
    if (!isFinite(value)) throw new Error(label + ' 不是有效数字');
    return value;
  }
  function connect() {
    var value = $('token').value.trim();
    if (!value) {
      setMessage('请输入 LIVEHUB_AUTH_TOKEN', 'error');
      return;
    }
    sessionStorage.setItem(TOKEN_KEY, value);
    refreshAll().then(startPolling);
  }
  function saveConfig() {
    try {
      var payload = {
        hostname: $('hostname').value.trim(),
        port: readNumber('port', '服务端口'),
        saveDirectory: $('saveDirectory').value.trim(),
        maxConcurrentTasks: readNumber('maxConcurrentTasks', '最大并发'),
        downloadTimeout: readNumber('downloadTimeout', '下载超时'),
        maxDownloadMB: readNumber('maxDownloadMB', '单文件上限')
      };
      var newToken = $('newToken').value.trim();
      if (newToken) payload.authToken = newToken;
      var oldHost = lastConfig ? lastConfig.hostname : payload.hostname;
      var oldPort = lastConfig ? Number(lastConfig.port) : payload.port;
      api('/api/v1/admin/config', { method: 'PUT', body: JSON.stringify(payload) })
        .then(function (result) {
          if (newToken) {
            sessionStorage.setItem(TOKEN_KEY, newToken);
            $('token').value = newToken;
          }
          if (oldHost !== payload.hostname || oldPort !== payload.port) {
            stopPolling();
            setMessage('配置已保存，服务正在重启；请访问 http://' + payload.hostname + ':' + String(payload.port) + '/', 'ok');
          } else {
            setMessage(result.message || '配置已保存', 'ok');
            setTimeout(refreshAll, 1600);
          }
        })
        .catch(function (error) {
          setMessage('保存失败：' + error.message, 'error');
        });
    } catch (error) {
      setMessage('保存失败：' + error.message, 'error');
    }
  }
  $('connectBtn').addEventListener('click', connect);
  $('forgetBtn').addEventListener('click', function () {
    sessionStorage.removeItem(TOKEN_KEY);
    $('token').value = '';
    stopPolling();
    lastConfig = null;
    setBadge(false, '未连接');
    setMessage('已清除本会话令牌');
    $('statusGrid').innerHTML = '<div class="empty">连接后显示状态</div>';
    $('logs').innerHTML = '<div class="empty">暂无日志</div>';
    $('tasks').innerHTML = '<div class="empty">暂无任务</div>';
  });
  $('saveBtn').addEventListener('click', saveConfig);
  $('logsRefresh').addEventListener('click', refreshAll);
  $('tasksRefresh').addEventListener('click', refreshAll);
  $('token').addEventListener('keydown', function (event) {
    if (event.key === 'Enter') connect();
  });
  var saved = token();
  if (saved) {
    $('token').value = saved;
    refreshAll().then(startPolling);
  }
})();
</script>
</body>
</html>
"""#
}
