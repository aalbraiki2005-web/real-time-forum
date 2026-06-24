import { getState, showToast } from './app.js';
import { navigate } from './router.js';
import { request, send, isOpen } from './ws.js';
import { renderSidebar } from './users.js';

let currentChatUser = null;

export function handleNewMessage(msg) {
  if (msg.from === getState().username) return;

  if (currentChatUser && msg.from === currentChatUser.username) {
    appendMessage({ from: msg.from, content: msg.content, at: msg.at, mine: false });
    send({ type: 'messages.read', user_id: currentChatUser.id });
  } else {
    incrementUnreadBadge(msg.from);
    showToast(`New message from ${msg.from}`, '');
  }
}

export function handleTyping(msg) {
  if (currentChatUser && msg.from === currentChatUser.username) {
    showTypingIndicator(msg.from);
  }
}

export function sendMessage(toUsername, content) {
  if (!isOpen()) {
    showToast('Not connected — reconnecting...', 'error');
    return;
  }
  send({ type: 'messages.send', to: toUsername, content });
}

let typingTimeout = null;
export function sendTyping(toUsername) {
  if (!isOpen()) return;
  if (typingTimeout) return;
  send({ type: 'typing', to: toUsername });
  typingTimeout = setTimeout(() => { typingTimeout = null; }, 2000);
}

export function renderChat() {
  if (!getState().loggedIn) {
    navigate('#home');
    return;
  }
  closeChat();
  document.body.classList.remove('chat-open');
  const app = document.getElementById('app');
  app.innerHTML = `
    <div class="chat-home-empty">
      <h2>Messages</h2>
      <p>Select a user from the list to start a conversation.</p>
    </div>`;
  renderSidebar();
}

export function openChat(userID, username) {
  currentChatUser = { id: userID, username };
  document.body.classList.add('chat-open');
  renderChatView(userID, username);
}

export function closeChat() {
  currentChatUser = null;
}

async function renderChatView(userID, username) {
  const app = document.getElementById('app');
  app.innerHTML = `
    <div class="chat-container">
      <div class="chat-header">
        <button class="back-btn" id="chat-back">← Back</button>
        <div class="chat-header-user">
          <div class="chat-avatar">${escapeHTML(username[0].toUpperCase())}</div>
          <div>
            <div class="chat-username">${escapeHTML(username)}</div>
            <div class="chat-status" id="chat-status">
              <span class="online-dot offline" id="chat-online-dot"></span>
              <span id="chat-online-label">offline</span>
            </div>
          </div>
        </div>
      </div>

      <div class="chat-messages" id="chat-messages">
        <div class="loading" id="chat-loading">Loading messages...</div>
      </div>

      <div class="chat-typing" id="chat-typing" style="display:none">
        <span>${escapeHTML(username)} is typing...</span>
      </div>

      <div class="chat-input-bar">
        <textarea id="chat-input" class="chat-input" placeholder="Type a message..." rows="1" maxlength="1000"></textarea>
        <button class="chat-send-btn" id="chat-send-btn">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" width="20" height="20">
            <path d="M3.478 2.405a.75.75 0 00-.926.94l2.432 7.905H13.5a.75.75 0 010 1.5H4.984l-2.432 7.905a.75.75 0 00.926.94 60.519 60.519 0 0018.445-8.986.75.75 0 000-1.218A60.517 60.517 0 003.478 2.405z"/>
          </svg>
        </button>
      </div>
    </div>`;

  document.getElementById('chat-back').addEventListener('click', () => {
    closeChat();
    navigate('#chat');
  });

  document.getElementById('chat-send-btn').addEventListener('click', () => doSend(username));

  const input = document.getElementById('chat-input');
  input.addEventListener('keydown', (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      doSend(username);
    } else {
      sendTyping(username);
    }
  });
  input.addEventListener('input', () => {
    input.style.height = 'auto';
    input.style.height = Math.min(input.scrollHeight, 120) + 'px';
  });

  updateChatOnlineStatus(username);

  send({ type: 'messages.read', user_id: userID });
  clearUnreadBadge(username);

  const initialCount = await loadMessages(userID, 10, 0, true);

  const msgContainer = document.getElementById('chat-messages');
  let offset = initialCount;
  let loadingMore = false;
  let hasMore = initialCount === 10;
  msgContainer.addEventListener('scroll', throttle(async () => {
    if (msgContainer.scrollTop < 60 && !loadingMore && hasMore) {
      loadingMore = true;
      const older = await loadMessages(userID, 10, offset, false);
      if (older < 10) hasMore = false;
      offset += older;
      loadingMore = false;
    }
  }, 200));
}

async function loadMessages(userID, limit, offset, scrollToBottom) {
  const container = document.getElementById('chat-messages');
  if (!container) return 0;

  let spinner = null;
  if (offset > 0) {
    spinner = document.createElement('div');
    spinner.className = 'load-more-spinner';
    spinner.textContent = 'Loading...';
    container.insertBefore(spinner, container.firstChild);
  }

  const resp = await request(
    { type: 'messages.list', user_id: userID, limit, offset },
    'messages.list'
  );

  if (spinner) spinner.remove();

  if (!resp || !Array.isArray(resp.messages)) return 0;
  const res = resp.messages;

  if (!currentChatUser || currentChatUser.id !== userID) return res.length;

  const myUsername = getState().username;

  if (offset === 0) {
    container.innerHTML = res.length === 0
      ? `<div class="chat-empty">No messages yet. Say hi to ${escapeHTML(currentChatUser ? currentChatUser.username : '')}!</div>`
      : '';
  }

  if (res.length === 0) {
    if (offset > 0) {
      const noMore = document.createElement('div');
      noMore.className = 'load-more-spinner';
      noMore.textContent = 'No more messages';
      container.insertBefore(noMore, container.firstChild);
    }
    return 0;
  }

  const prevHeight = container.scrollHeight;
  const fragment = document.createDocumentFragment();
  res.forEach(msg => fragment.appendChild(buildMessageEl(msg, myUsername)));

  if (offset === 0) {
    container.appendChild(fragment);
  } else {
    container.insertBefore(fragment, container.firstChild);
    container.scrollTop = container.scrollHeight - prevHeight;
  }

  if (scrollToBottom) container.scrollTop = container.scrollHeight;

  return res.length;
}

function appendMessage({ from, content, at, mine }) {
  const container = document.getElementById('chat-messages');
  if (!container) return;

  const empty = container.querySelector('.chat-empty');
  if (empty) empty.remove();

  const myUsername = getState().username;
  const isMine = mine !== undefined ? mine : (from === myUsername);

  const el = document.createElement('div');
  el.className = `message-bubble ${isMine ? 'mine' : 'theirs'}`;
  el.innerHTML = `
    <div class="message-content">${escapeHTML(content)}</div>
    <div class="message-time">${escapeHTML(from)} · ${escapeHTML(at)}</div>`;
  container.appendChild(el);
  container.scrollTop = container.scrollHeight;
}

function buildMessageEl(msg, myUsername) {
  const isMine = msg.sender === myUsername || msg.sender_id === getState().userID;
  const senderName = msg.sender || (isMine ? myUsername : '');
  const el = document.createElement('div');
  el.className = `message-bubble ${isMine ? 'mine' : 'theirs'}`;
  el.innerHTML = `
    <div class="message-content">${escapeHTML(msg.content)}</div>
    <div class="message-time">${escapeHTML(senderName)} · ${escapeHTML(msg.created_at)}</div>`;
  return el;
}

let typingHideTimer = null;
function showTypingIndicator() {
  const el = document.getElementById('chat-typing');
  if (!el) return;
  el.style.display = 'block';
  if (typingHideTimer) clearTimeout(typingHideTimer);
  typingHideTimer = setTimeout(() => { el.style.display = 'none'; }, 3000);
}

export function updateOnlineStatus(onlineList) {
  document.querySelectorAll('.sidebar-user').forEach(el => {
    const uname = el.dataset.username;
    const dot = el.querySelector('.online-dot');
    if (!dot) return;
    if (onlineList.includes(uname)) {
      dot.classList.add('online'); dot.classList.remove('offline');
    } else {
      dot.classList.add('offline'); dot.classList.remove('online');
    }
  });
  if (currentChatUser) updateChatOnlineStatus(currentChatUser.username);
}

function updateChatOnlineStatus(username) {
  const dot = document.getElementById('chat-online-dot');
  const label = document.getElementById('chat-online-label');
  if (!dot || !label) return;
  const sidebarDot = document.querySelector(`.sidebar-user[data-username="${cssEscape(username)}"] .online-dot`);
  const isOnline = sidebarDot ? sidebarDot.classList.contains('online') : false;
  dot.className = `online-dot ${isOnline ? 'online' : 'offline'}`;
  label.textContent = isOnline ? 'online' : 'offline';
}

function incrementUnreadBadge(username) {
  const userEl = document.querySelector(`.sidebar-user[data-username="${cssEscape(username)}"]`);
  if (!userEl) return;
  let badge = userEl.querySelector('.unread-badge');
  if (!badge) {
    badge = document.createElement('span');
    badge.className = 'unread-badge';
    badge.textContent = '0';
    const right = userEl.querySelector('.sidebar-right') || userEl;
    right.appendChild(badge);
  }
  badge.textContent = String(parseInt(badge.textContent || '0', 10) + 1);
}

function clearUnreadBadge(username) {
  const badge = document.querySelector(`.sidebar-user[data-username="${cssEscape(username)}"] .unread-badge`);
  if (badge) badge.remove();
}

function doSend(toUsername) {
  const input = document.getElementById('chat-input');
  if (!input) return;
  const content = input.value.trim();
  if (!content) return;
  sendMessage(toUsername, content);
  appendMessage({ from: getState().username, content, at: nowStr(), mine: true });
  input.value = '';
  input.style.height = 'auto';
}

function nowStr() {
  const d = new Date();
  return d.getFullYear() + '-' +
    String(d.getMonth() + 1).padStart(2, '0') + '-' +
    String(d.getDate()).padStart(2, '0') + ' ' +
    String(d.getHours()).padStart(2, '0') + ':' +
    String(d.getMinutes()).padStart(2, '0');
}

function escapeHTML(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function cssEscape(str) {
  return String(str).replace(/["\\]/g, '\\$&');
}

function throttle(fn, delay) {
  let last = 0;
  return function (...args) {
    const now = Date.now();
    if (now - last >= delay) { last = now; fn.apply(this, args); }
  };
}
