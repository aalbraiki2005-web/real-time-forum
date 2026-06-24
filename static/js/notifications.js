import { navigate } from './router.js';
import { getState } from './app.js';
import { timeAgo } from './posts.js';
import { send } from './ws.js';

const MAX = 50;
let notifications = [];
let nextId = 1;
let panelOpen = false;
const loadedServerIds = new Set();

function esc(s) {
  return String(s == null ? '' : s)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

const ICONS = {
  comment: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M12 20.25c4.97 0 9-3.694 9-8.25s-4.03-8.25-9-8.25S3 7.444 3 12c0 2.104.859 4.023 2.273 5.48.432.447.74 1.04.586 1.641a4.483 4.483 0 01-.923 1.785A5.969 5.969 0 006 21c1.282 0 2.47-.402 3.445-1.087.81.22 1.668.337 2.555.337z"/></svg>`,
  like: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><path d="M7.493 18.75c-.425 0-.82-.236-.975-.632A7.48 7.48 0 016 15.375c0-1.75.599-3.358 1.602-4.634.151-.192.373-.309.6-.397.473-.183.89-.514 1.212-.924a9.042 9.042 0 012.861-2.4c.723-.384 1.35-.956 1.653-1.715a4.498 4.498 0 00.322-1.672V3a.75.75 0 01.75-.75 2.25 2.25 0 012.25 2.25c0 1.152-.26 2.243-.723 3.218-.266.558.107 1.282.725 1.282h3.126c1.026 0 1.945.694 2.054 1.715.045.422.068.85.068 1.285a11.95 11.95 0 01-2.649 7.521c-.388.482-.987.729-1.605.729H14.23c-.483 0-.964-.078-1.423-.23l-3.114-1.04a4.501 4.501 0 00-1.423-.23h-.777z"/></svg>`,
  dislike: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" style="transform:rotate(180deg)"><path d="M7.493 18.75c-.425 0-.82-.236-.975-.632A7.48 7.48 0 016 15.375c0-1.75.599-3.358 1.602-4.634.151-.192.373-.309.6-.397.473-.183.89-.514 1.212-.924a9.042 9.042 0 012.861-2.4c.723-.384 1.35-.956 1.653-1.715a4.498 4.498 0 00.322-1.672V3a.75.75 0 01.75-.75 2.25 2.25 0 012.25 2.25c0 1.152-.26 2.243-.723 3.218-.266.558.107 1.282.725 1.282h3.126c1.026 0 1.945.694 2.054 1.715.045.422.068.85.068 1.285a11.95 11.95 0 01-2.649 7.521c-.388.482-.987.729-1.605.729H14.23c-.483 0-.964-.078-1.423-.23l-3.114-1.04a4.501 4.501 0 00-1.423-.23h-.777z"/></svg>`,
  message: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M21.75 6.75v10.5a2.25 2.25 0 01-2.25 2.25h-15a2.25 2.25 0 01-2.25-2.25V6.75m19.5 0A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25m19.5 0v.243a2.25 2.25 0 01-1.07 1.916l-7.5 4.615a2.25 2.25 0 01-2.36 0L3.32 8.91a2.25 2.25 0 01-1.07-1.916V6.75"/></svg>`,
};

function iconFor(kind) {
  if (kind === 'comment') return ICONS.comment;
  if (kind === 'like' || kind === 'comment_like') return ICONS.like;
  if (kind === 'dislike' || kind === 'comment_dislike') return ICONS.dislike;
  if (kind === 'message') return ICONS.message;
  return ICONS.comment;
}

function textFor(n) {
  const who = `<strong>${esc(n.actor)}</strong>`;
  const title = n.postTitle ? `: <span class="notif-title">${esc(n.postTitle)}</span>` : '';
  switch (n.kind) {
    case 'comment': return `${who} commented on your post${title}`;
    case 'like': return `${who} liked your post${title}`;
    case 'dislike': return `${who} disliked your post${title}`;
    case 'comment_like': return `${who} liked your comment`;
    case 'comment_dislike': return `${who} disliked your comment`;
    case 'message': return `${who} sent you a message`;
    default: return who;
  }
}

function targetHash(n) {
  if (n.kind === 'message') return '#chat';
  if (n.postId) return `#post?id=${n.postId}`;
  return '#home';
}

function add(n) {
  n.id = nextId++;
  n.read = false;
  n.time = new Date().toISOString();
  notifications.unshift(n);
  if (notifications.length > MAX) notifications.length = MAX;
  renderBadge();
  if (panelOpen) renderList();
}

export function handleNotification(msg) {
  if (!msg || !msg.kind) return;
  add({
    kind: msg.kind,
    actor: msg.actor || 'Someone',
    postId: msg.post_id || 0,
    commentId: msg.comment_id || 0,
    postTitle: msg.post_title || '',
  });
}

export function handleMessageNotification(msg) {
  if (!msg || !msg.from) return;
  if (msg.from === getState().username) return;
  add({ kind: 'message', actor: msg.from, postId: 0, commentId: 0, postTitle: '' });
}

export function loadNotifications(list) {
  if (Array.isArray(list)) {
    list.forEach(msg => {
      if (!msg || !msg.kind) return;
      if (msg.id != null) {
        if (loadedServerIds.has(msg.id)) return;
        loadedServerIds.add(msg.id);
      }
      notifications.push({
        id: nextId++,
        read: false,
        time: msg.created_at || new Date().toISOString(),
        kind: msg.kind,
        actor: msg.actor || 'Someone',
        postId: msg.post_id || 0,
        commentId: msg.comment_id || 0,
        postTitle: msg.post_title || '',
      });
    });
    if (notifications.length > MAX) notifications.length = MAX;
  }
  renderBadge();
  if (panelOpen) renderList();
}

export function clearNotifications() {
  notifications = [];
  loadedServerIds.clear();
  closePanel();
  renderBadge();
}

function unreadCount() {
  return notifications.reduce((a, n) => a + (n.read ? 0 : 1), 0);
}

function markAllRead() {
  notifications.forEach(n => (n.read = true));
  send({ type: 'notifications.markread' });
  renderBadge();
  if (panelOpen) renderList();
}

function onItemClick(id) {
  const n = notifications.find(x => x.id === id);
  if (!n) return;
  n.read = true;
  renderBadge();
  closePanel();
  navigate(targetHash(n));
}

function renderBadge() {
  const badge = document.getElementById('notif-badge');
  if (!badge) return;
  const n = unreadCount();
  if (n > 0) {
    badge.textContent = n > 99 ? '99+' : String(n);
    badge.style.display = '';
  } else {
    badge.style.display = 'none';
  }
}

function openPanel() {
  const wrap = document.getElementById('notif-wrap');
  if (!wrap) return;
  let panel = document.getElementById('notif-panel');
  if (!panel) {
    panel = document.createElement('div');
    panel.id = 'notif-panel';
    panel.className = 'notif-panel';
    wrap.appendChild(panel);
  }
  panelOpen = true;
  renderList();
  setTimeout(() => document.addEventListener('click', outsideClick), 0);
}

function closePanel() {
  panelOpen = false;
  const panel = document.getElementById('notif-panel');
  if (panel) panel.remove();
  document.removeEventListener('click', outsideClick);
}

function togglePanel() {
  if (panelOpen) closePanel();
  else openPanel();
}

function outsideClick(e) {
  const wrap = document.getElementById('notif-wrap');
  if (wrap && !wrap.contains(e.target)) closePanel();
}

function renderList() {
  const panel = document.getElementById('notif-panel');
  if (!panel) return;

  const items = notifications.length
    ? notifications.map(n => `
        <div class="notif-item ${n.read ? '' : 'unread'}" data-notif-id="${n.id}">
          <div class="notif-icon">${iconFor(n.kind)}</div>
          <div class="notif-body">
            <div class="notif-text">${textFor(n)}</div>
            <div class="notif-time">${esc(timeAgo(n.time))}</div>
          </div>
        </div>`).join('')
    : `<div class="notif-empty">No notifications yet.</div>`;

  panel.innerHTML = `
    <div class="notif-panel-header">
      <h4>Notifications</h4>
      <button type="button" class="notif-mark-all" id="notif-mark-all">Mark all as read</button>
    </div>
    <div class="notif-list">${items}</div>`;

  panel.querySelector('#notif-mark-all').addEventListener('click', e => {
    e.stopPropagation();
    markAllRead();
  });
  panel.querySelectorAll('.notif-item').forEach(el => {
    el.addEventListener('click', () => onItemClick(Number(el.dataset.notifId)));
  });
}

export function initNotifications() {
  const btn = document.getElementById('nav-notif-btn');
  if (!btn) return;
  btn.addEventListener('click', e => {
    e.stopPropagation();
    togglePanel();
  });
  renderBadge();
}
