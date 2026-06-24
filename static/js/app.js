import { initRouter, navigate, applyLayout } from './router.js';
import { doLogout } from './auth.js';
import { renderSidebar } from './users.js';
import { connect, setOnOpen, setOnConnLost, setOnConnError, request, onBroadcast } from './ws.js';
import { handleNewPost, handleNewComment, handlePostLiked, handlePostDeleted, handleCommentReacted, handleCommentDeleted } from './posts.js';
import { handleNewMessage, handleTyping, updateOnlineStatus } from './chat.js';
import { initNotifications, handleNotification, handleMessageNotification, clearNotifications, loadNotifications } from './notifications.js';

let state = { loggedIn: false, username: '', userID: 0 };

export const getState = () => state;
export const setState = patch => { state = { ...state, ...patch }; };

export function showToast(msg, type = '') {
  const t = document.createElement('div');
  t.className = 'toast' + (type ? ' ' + type : '');
  t.textContent = msg;
  document.body.appendChild(t);
  setTimeout(() => t.remove(), 3000);
}

const app = () => document.getElementById('app');

export function applyAuth(me) {
  if (me && me.ok) {
    setState({ loggedIn: true, username: me.username, userID: me.user_id });
    document.getElementById('navbar').style.display = '';
    document.getElementById('nav-username').textContent = me.username;
    renderSidebar();
  } else {
    setState({ loggedIn: false, username: '', userID: 0 });
    document.getElementById('navbar').style.display = 'none';
    const list = document.getElementById('sidebar-users');
    if (list) list.innerHTML = '';
    clearNotifications();
  }
  applyLayout();
}

let authReadyResolvers = [];
export function waitAuthReady() {
  return new Promise(resolve => authReadyResolvers.push(resolve));
}
function signalAuthReady() {
  const rs = authReadyResolvers;
  authReadyResolvers = [];
  rs.forEach(r => r());
}

onBroadcast('posts.new', handleNewPost);
onBroadcast('comments.new', handleNewComment);
onBroadcast('comments.reacted', handleCommentReacted);
onBroadcast('comments.deleted', handleCommentDeleted);
onBroadcast('posts.liked', handlePostLiked);
onBroadcast('posts.deleted', handlePostDeleted);
onBroadcast('users.online', m => updateOnlineStatus(m.online || []));
onBroadcast('message', handleNewMessage);
onBroadcast('message', handleMessageNotification);
onBroadcast('notification', handleNotification);
onBroadcast('typing', handleTyping);
onBroadcast('error', m => showToast(m.message || 'Something went wrong', 'error'));

setOnConnLost(() => showToast('Connection lost. Reconnecting…', 'error'));
setOnConnError(() => showToast('Connection error', 'error'));

setOnOpen(async () => {
  const me = await request({ type: 'auth.check' }, 'auth.me');
  applyAuth(me);
  signalAuthReady();
  if (me && me.ok) {
    const res = await request({ type: 'notifications.load' }, 'notifications.load');
    if (res && res.notifications) loadNotifications(res.notifications);
  }
});

let routerStarted = false;

async function boot() {
  const ready = waitAuthReady();
  connect();
  await ready;

  document.getElementById('nav-home-btn').addEventListener('click', () => navigate('#home'));
  document.getElementById('nav-chat-btn').addEventListener('click', () => navigate('#chat'));
  document.getElementById('nav-profile-btn').addEventListener('click', () => navigate('#profile'));
  document.getElementById('nav-username').addEventListener('click', () => navigate('#profile'));
  document.getElementById('nav-logout-btn').addEventListener('click', () => doLogout());
  initNotifications();

  if (!routerStarted) {
    routerStarted = true;
    initRouter();
  }
}

boot();
