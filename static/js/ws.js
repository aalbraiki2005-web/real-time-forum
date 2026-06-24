let socket = null;
let reconnectTimer = null;
let onOpenCb = null;
let onConnLostCb = null;
let onConnErrorCb = null;
let lostNotified = false;

const pending = {};
const broadcastHandlers = {};
let openWaiters = [];

const REQUEST_TIMEOUT = 10000;

export function setOnOpen(fn) { onOpenCb = fn; }

export function setOnConnLost(fn) { onConnLostCb = fn; }
export function setOnConnError(fn) { onConnErrorCb = fn; }

export function onBroadcast(type, fn) {
  (broadcastHandlers[type] ||= []).push(fn);
}

export function isOpen() {
  return !!socket && socket.readyState === WebSocket.OPEN;
}

export function waitOpen() {
  if (isOpen()) return Promise.resolve();
  return new Promise(resolve => openWaiters.push(resolve));
}

export function connect() {
  if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
    return;
  }
  const proto = location.protocol === 'https:' ? 'wss' : 'ws';
  socket = new WebSocket(`${proto}://${location.host}/ws`);

  socket.onopen = () => {
    if (reconnectTimer) { clearTimeout(reconnectTimer); reconnectTimer = null; }
    lostNotified = false;
    const waiters = openWaiters;
    openWaiters = [];
    waiters.forEach(r => r());
    if (onOpenCb) onOpenCb();
  };

  socket.onmessage = (e) => {
    let msg;
    try { msg = JSON.parse(e.data); }
    catch (err) { console.error('[WS] parse error', err); return; }
    dispatch(msg);
  };

  socket.onclose = () => {
    socket = null;
    for (const type of Object.keys(pending)) {
      pending[type].forEach(p => { clearTimeout(p.timer); p.resolve(null); });
      delete pending[type];
    }
    if (!lostNotified) {
      lostNotified = true;
      if (onConnLostCb) onConnLostCb();
    }
    reconnectTimer = setTimeout(connect, 3000);
  };

  socket.onerror = (e) => {
    console.error('[WS] error', e);
    if (onConnErrorCb) onConnErrorCb();
  };
}

export function disconnect() {
  if (reconnectTimer) { clearTimeout(reconnectTimer); reconnectTimer = null; }
  if (socket) {
    const s = socket;
    socket = null;
    s.onclose = null;
    s.close();
  }
}

export function reconnect() {
  disconnect();
  connect();
  return waitOpen();
}

export function send(msg) {
  if (isOpen()) socket.send(JSON.stringify(msg));
}

export function request(reqMsg, respType) {
  return new Promise(resolve => {
    const entry = { resolve, timer: null };
    entry.timer = setTimeout(() => {
      const q = pending[respType];
      if (q) {
        const i = q.indexOf(entry);
        if (i !== -1) q.splice(i, 1);
      }
      resolve(null);
    }, REQUEST_TIMEOUT);
    (pending[respType] ||= []).push(entry);
    send(reqMsg);
  });
}

function dispatch(msg) {
  const q = pending[msg.type];
  if (q && q.length) {
    const entry = q.shift();
    clearTimeout(entry.timer);
    entry.resolve(msg);
    return;
  }
  const handlers = broadcastHandlers[msg.type];
  if (handlers) handlers.forEach(fn => fn(msg));
}
