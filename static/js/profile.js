import { navigate, goBack } from './router.js';
import { getState } from './app.js';
import { request } from './ws.js';
import { timeAgo } from './posts.js';

const app = () => document.getElementById('app');

const firstChar = s => (s && s.length > 0 ? s[0].toUpperCase() : '?');

function esc(s) {
  return String(s == null ? '' : s)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

const ICON = {
  like: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><path d="M7.493 18.75c-.425 0-.82-.236-.975-.632A7.48 7.48 0 016 15.375c0-1.75.599-3.358 1.602-4.634.151-.192.373-.309.6-.397.473-.183.89-.514 1.212-.924a9.042 9.042 0 012.861-2.4c.723-.384 1.35-.956 1.653-1.715a4.498 4.498 0 00.322-1.672V3a.75.75 0 01.75-.75 2.25 2.25 0 012.25 2.25c0 1.152-.26 2.243-.723 3.218-.266.558.107 1.282.725 1.282h3.126c1.026 0 1.945.694 2.054 1.715.045.422.068.85.068 1.285a11.95 11.95 0 01-2.649 7.521c-.388.482-.987.729-1.605.729H14.23c-.483 0-.964-.078-1.423-.23l-3.114-1.04a4.501 4.501 0 00-1.423-.23h-.777zM2.331 10.977a11.969 11.969 0 00-.831 4.398 12 12 0 00.52 3.507c.26.85 1.084 1.368 1.973 1.368H4.9c.445 0 .72-.498.523-.898a8.963 8.963 0 01-.924-3.977c0-1.708.476-3.305 1.302-4.666.245-.403-.028-.959-.5-.959H4.25c-.832 0-1.612.453-1.918 1.227z"/></svg>`,
  dislike: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M7.5 15h2.25m8.024-9.75c.011.05.028.1.052.148.591 1.2.924 2.55.924 3.977a8.96 8.96 0 01-.999 4.125m.023-8.25c-.076-.365.183-.75.575-.75h.908c.889 0 1.713.518 1.972 1.368.339 1.11.521 2.287.521 3.507 0 1.553-.295 3.036-.831 4.398C20.613 14.547 19.833 15 19 15h-1.053c-.472 0-.745-.556-.5-.96a8.95 8.95 0 00.303-.54m.023-8.25H16.48a4.5 4.5 0 01-1.423-.23l-3.114-1.04a4.5 4.5 0 00-1.423-.23H6.504c-.618 0-1.217.247-1.605.729A11.95 11.95 0 002.25 12c0 .434.023.863.068 1.285C2.427 14.306 3.346 15 4.372 15h3.126c.618 0 .991.724.725 1.282A7.471 7.471 0 007.5 19.5a2.25 2.25 0 002.25 2.25.75.75 0 00.75-.75v-.633c0-.573.11-1.14.322-1.672.304-.76.93-1.33 1.653-1.715a9.04 9.04 0 002.86-2.4c.498-.634 1.226-1.08 2.032-1.08h.384"/></svg>`,
  comment: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M12 20.25c4.97 0 9-3.694 9-8.25s-4.03-8.25-9-8.25S3 7.444 3 12c0 2.104.859 4.023 2.273 5.48.432.447.74 1.04.586 1.641a4.483 4.483 0 01-.923 1.785A5.969 5.969 0 006 21c1.282 0 2.47-.402 3.445-1.087.81.22 1.668.337 2.555.337z"/></svg>`,
};

function postCard(p) {
  const img = p.ImagePath
    ? `<div class="post-thumbnail-wrapper"><img src="${esc(p.ImagePath)}" alt="Post image" class="post-thumbnail" /></div>`
    : '';
  return `
    <article class="post-card post-card-hoverable" data-post-link="${p.ID}" style="cursor:pointer">
      <div class="post-header">
        <div class="post-author">
          <div class="post-author-avatar">${firstChar(p.Username)}</div>
          <div class="post-author-info"><h4>${esc(p.Username)}</h4></div>
        </div>
        <span class="post-time">${esc(timeAgo(p.CreatedAtRaw))}</span>
      </div>
      <h3 class="post-title">${esc(p.Title)}</h3>
      ${img}
      <p class="post-content post-preview">${esc(p.Content)}</p>
      <div class="home-post-stats">
        <span class="home-stat like-stat">${ICON.like} <span class="like-count">${p.LikeCount}</span></span>
        <span class="home-stat dislike-stat">${ICON.dislike} <span class="dislike-count">${p.DislikeCount}</span></span>
        <span class="home-stat comment-stat">${ICON.comment} ${p.CommentCount} Comments</span>
      </div>
    </article>`;
}

function commentCard(c) {
  return `
    <article class="post-card post-card-hoverable profile-comment" data-post-link="${c.PostID}" style="cursor:pointer">
      <div class="profile-comment-on">on <span class="profile-comment-title">${esc(c.PostTitle)}</span></div>
      <p class="post-content">${esc(c.Content)}</p>
      <span class="post-time">${esc(timeAgo(c.CreatedAtRaw || c.CreatedAt))}</span>
    </article>`;
}

const TABS = [
  { key: 'posts', label: 'My Posts', type: 'profile.posts', empty: "You haven't created any posts yet." },
  { key: 'liked', label: 'Liked', type: 'profile.liked', empty: "You haven't liked any posts yet." },
  { key: 'disliked', label: 'Disliked', type: 'profile.disliked', empty: "You haven't disliked any posts yet." },
  { key: 'comments', label: 'My Comments', type: 'profile.comments', empty: "You haven't written any comments yet." },
];

let activeTab = 'posts';

function wireCardLinks(container) {
  container.querySelectorAll('[data-post-link]').forEach(el => {
    el.addEventListener('click', () => navigate('#post?id=' + el.getAttribute('data-post-link')));
  });
}

async function loadTab(key) {
  activeTab = key;
  const tab = TABS.find(t => t.key === key);
  if (!tab) return;

  app().querySelectorAll('.tab-link').forEach(b => {
    b.classList.toggle('active', b.dataset.tab === key);
  });

  const body = document.getElementById('profile-tab-body');
  if (!body) return;
  body.innerHTML = `<div class="loading">Loading…</div>`;

  const res = await request({ type: tab.type }, tab.type);
  if (!res) {
    body.innerHTML = `<div class="no-posts"><h3>Could not load content</h3></div>`;
    return;
  }

  if (key === 'comments') {
    const comments = Array.isArray(res.comments) ? res.comments : [];
    body.innerHTML = comments.length
      ? comments.map(commentCard).join('')
      : `<div class="no-posts"><h3>Nothing here yet</h3><p>${esc(tab.empty)}</p></div>`;
  } else {
    const posts = Array.isArray(res.posts) ? res.posts : [];
    body.innerHTML = posts.length
      ? `<div class="posts-feed">${posts.map(postCard).join('')}</div>`
      : `<div class="no-posts"><h3>Nothing here yet</h3><p>${esc(tab.empty)}</p></div>`;
  }

  wireCardLinks(body);
}

export async function renderProfile() {
  if (!getState().loggedIn) {
    navigate('#home');
    return;
  }

  app().innerHTML = `<div class="loading">Loading profile…</div>`;

  const res = await request({ type: 'profile.get' }, 'profile.get');
  if (!res || !res.profile) {
    app().innerHTML = `<div class="no-posts"><h3>Could not load profile</h3></div>`;
    return;
  }
  const p = res.profile;
  const fullName = [p.FirstName, p.LastName].filter(Boolean).join(' ');

  const infoRow = (label, value) =>
    `<div class="profile-info-item"><span class="profile-info-label">${esc(label)}</span><span class="profile-info-value">${esc(value || '—')}</span></div>`;

  const tabButtons = TABS.map(
    t => `<button type="button" class="tab-link ${t.key === activeTab ? 'active' : ''}" data-tab="${t.key}">${esc(t.label)}</button>`
  ).join('');

  app().innerHTML = `
    <button class="back-btn" id="profile-back-btn">← Back</button>
    <section class="profile-header">
      <div class="profile-avatar">${firstChar(p.Username)}</div>
      <div class="profile-username">${esc(p.Username)}</div>
      ${fullName ? `<div class="profile-email">${esc(fullName)}</div>` : ''}
      <div class="profile-info-grid">
        ${infoRow('Username', p.Username)}
        ${infoRow('First Name', p.FirstName)}
        ${infoRow('Last Name', p.LastName)}
        ${infoRow('Email', p.Email)}
        ${infoRow('Age', p.Age ? String(p.Age) : '')}
        ${infoRow('Gender', p.Gender)}
      </div>
    </section>

    <nav class="profile-tabs">${tabButtons}</nav>

    <div id="profile-tab-body"></div>`;

  document.getElementById('profile-back-btn').addEventListener('click', () => goBack());

  app().querySelectorAll('.tab-link').forEach(btn => {
    btn.addEventListener('click', () => loadTab(btn.dataset.tab));
  });

  loadTab(activeTab);
}
