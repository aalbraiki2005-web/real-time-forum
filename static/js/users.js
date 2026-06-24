import { request } from './ws.js';
import { openChat } from './chat.js';

function escapeHTML(str) {
  return String(str == null ? '' : str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

export async function renderSidebar() {
  const list = document.getElementById('sidebar-users');
  if (!list) return;

  const resp = await request({ type: 'users.list' }, 'users.list');
  if (!resp || !Array.isArray(resp.users)) return;
  const res = resp.users;

  res.sort((a, b) => {
    if (a.last_message_at && b.last_message_at)
      return new Date(b.last_message_at) - new Date(a.last_message_at);
    if (a.last_message_at) return -1;
    if (b.last_message_at) return 1;
    return a.username.localeCompare(b.username);
  });

  list.innerHTML = res.map(u => `
    <div class="sidebar-user" data-username="${escapeHTML(u.username)}" data-userid="${u.id}">
      <div class="sidebar-avatar">${escapeHTML(u.username[0].toUpperCase())}</div>
      <div class="sidebar-user-info">
        <span class="sidebar-uname">${escapeHTML(u.username)}</span>
      </div>
      <div class="sidebar-right">
        <span class="online-dot ${u.online ? 'online' : 'offline'}"></span>
        ${u.unread_count > 0 ? `<span class="unread-badge">${u.unread_count}</span>` : ''}
      </div>
    </div>`).join('');

  list.querySelectorAll('.sidebar-user').forEach(el => {
    el.addEventListener('click', () => {
      const userID = parseInt(el.dataset.userid, 10);
      const username = el.dataset.username;
      openChat(userID, username);
    });
  });
}

