import { renderLogin, renderRegister } from './auth.js';
import { renderHome, renderPost } from './posts.js';
import { renderChat } from './chat.js';
import { renderProfile } from './profile.js';
import { renderError } from './error.js';
import { getState } from './app.js';

export function navigate(hash) {
  if (window.location.hash === hash) {
    route();
  } else {
    window.location.hash = hash;
  }
}

function getHashParam(param) {
  const hash = window.location.hash;
  const qIndex = hash.indexOf('?');
  if (qIndex === -1) return null;
  return new URLSearchParams(hash.slice(qIndex + 1)).get(param);
}

export function applyLayout() {
  const hash = window.location.hash.split('?')[0] || '#home';
  const onChat = hash === '#chat' && getState().loggedIn;
  const sidebar = document.getElementById('sidebar');
  const main = document.getElementById('app');
  if (sidebar) sidebar.style.display = onChat ? '' : 'none';
  if (main) main.classList.toggle('no-sidebar', !onChat);

  document.body.classList.toggle('chat-page', onChat);
  if (!onChat) document.body.classList.remove('chat-open');

  const chatBtn = document.getElementById('nav-chat-btn');
  if (chatBtn) chatBtn.style.display = hash === '#chat' ? 'none' : '';

  const homeBtn = document.getElementById('nav-home-btn');
  if (homeBtn) homeBtn.style.display = hash === '#home' ? 'none' : '';

  const profileBtn = document.getElementById('nav-profile-btn');
  if (profileBtn) profileBtn.style.display = hash === '#profile' ? 'none' : '';
}

let previousRoute = '#home';
let currentRoute = null;

export function getPreviousRoute() {
  return previousRoute || '#home';
}

export function goBack() {
  const prev = getPreviousRoute();
  const current = window.location.hash || '#home';
  navigate(!prev || prev === current ? '#home' : prev);
}

function route() {
  applyLayout();
  if (currentRoute !== null && currentRoute !== window.location.hash) {
    previousRoute = currentRoute;
  }
  currentRoute = window.location.hash || '#home';

  const hash = window.location.hash.split('?')[0] || '#home';
  switch (hash) {
    case '#login':
    case '#register':
      if (getState().loggedIn) {
        navigate('#home');
        break;
      }
      if (hash === '#login') renderLogin();
      else renderRegister();
      break;
    case '#home':
      renderHome();
      break;
    case '#post':
      renderPost(getHashParam('id'));
      break;
    case '#chat':
      renderChat();
      break;
    case '#profile':
      renderProfile();
      break;
    case '#error':
      renderError(getHashParam('code'));
      break;
    default:
      navigate('#home');
  }
}

export function initRouter() {
  if (window.location.hash) {
    history.replaceState(null, '', window.location.pathname + window.location.search);
  }
  window.addEventListener('hashchange', route);
  window.addEventListener('popstate', route);
  route();
}
