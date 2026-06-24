import API from './api.js';
import { navigate, goBack } from './router.js';
import { getState, showToast } from './app.js';
import { request, send, isOpen } from './ws.js';

const app = () => document.getElementById('app');

let currentCategory = 0;
let currentCategoryName = '';
let currentPostID = 0;
let deletingPostID = 0;
const firstChar = s => (s && s.length > 0 ? s[0].toUpperCase() : '?');

function esc(s) {
  return String(s == null ? '' : s)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

export function timeAgo(dateString) {
  if (!dateString) return '';
  const s = String(dateString).trim();

  let ms = Date.parse(s);
  if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/.test(s)) {
    ms = Date.parse(s.replace(' ', 'T') + 'Z');
  }
  if (isNaN(ms)) return s;

  let diff = Date.now() - ms;
  if (diff < 0) diff = 0;

  const min = Math.floor(diff / 60000);
  const hr = Math.floor(min / 60);
  const day = Math.floor(hr / 24);

  if (min < 1) return 'Just now';
  if (min < 60) return `${min}m`;
  if (hr < 24) return `${hr}h`;
  if (day < 7) return `${day}d`;
  if (day < 30) return `${Math.floor(day / 7)}w`;
  if (day < 365) return `${Math.floor(day / 30)}mo`;
  return `${Math.floor(day / 365)}y`;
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

export async function renderHome(categoryID = 0) {
  currentPostID = 0;
  app().innerHTML = `<div class="loading">Loading posts…</div>`;

  const cat = Number(categoryID) || 0;

  const [postsRes, catsRes] = await Promise.all([
    request({ type: 'posts.list', category_id: cat }, 'posts.list'),
    request({ type: 'categories.list' }, 'categories.list'),
  ]);

  if (!postsRes) {
    app().innerHTML = `<div class="no-posts"><h3>Could not load posts</h3></div>`;
    return;
  }
  const posts = Array.isArray(postsRes.posts) ? postsRes.posts : [];
  const cats = catsRes && Array.isArray(catsRes.categories) ? catsRes.categories : [];

  currentCategory = cat;
  const activeCat = cats.find(c => c.ID === cat);
  currentCategoryName = activeCat ? activeCat.Name : '';

  const filterOptions = ['<option value="0">All Categories</option>']
    .concat(cats.map(c => `<option value="${c.ID}" ${c.ID === cat ? 'selected' : ''}>${esc(c.Name)}</option>`))
    .join('');

  const catCheckboxes = cats
    .map(
      c => `
      <label class="category-checkbox-wrapper">
        <input type="checkbox" name="cp-cat" value="${c.ID}" class="category-checkbox" />
        <span class="category-checkbox-label">${esc(c.Name)}</span>
      </label>`
    )
    .join('');

  const feed = posts.length
    ? posts.map(postCard).join('')
    : `<div class="no-posts"><h3>No Posts Yet</h3><p>Be the first to create a post!</p></div>`;

  app().innerHTML = `
    <section class="filter-section">
      <div class="filter-wrapper">
        <label class="filter-label" for="cat-filter">Filter by Category:</label>
        <select id="cat-filter" class="filter-select">${filterOptions}</select>
      </div>
    </section>

    ${getState().loggedIn ? `
    <section class="create-post">
      <div class="create-post-header">
        <div class="user-avatar">${firstChar(getState().username)}</div>
        <h3 class="create-post-heading">Create New Post</h3>
      </div>
      <input type="text" id="cp-title" class="create-post-title" placeholder="Post title..." maxlength="50" />
      <textarea id="cp-content" class="create-post-input" placeholder="What's on your mind?" maxlength="500"></textarea>
      <div class="create-post-categories">
        <span class="categories-label">Select Categories (at least one):</span>
        <div class="categories-grid">${catCheckboxes}</div>
      </div>
      <div class="create-post-actions">
        <label class="attach-image-btn" for="cp-image" title="Attach an image (JPEG, PNG, GIF · max 20 MB)">
          <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M2.25 15.75l5.159-5.159a2.25 2.25 0 013.182 0l5.159 5.159m-1.5-1.5l1.409-1.409a2.25 2.25 0 013.182 0l2.909 2.909M3 18.75V7.5a2.25 2.25 0 012.25-2.25h13.5A2.25 2.25 0 0121 7.5v11.25m-18 0A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75m-18 0v-7.5A2.25 2.25 0 015.25 9H21"/></svg>
          Attach Image
        </label>
        <input type="file" id="cp-image" accept="image/jpeg,image/png,image/gif" class="attach-image-input" />
        <button type="button" class="post-btn" id="submit-post-btn">Post</button>
      </div>
    </section>` : `
    <section class="create-post">
      <p>You're browsing as a guest. <a href="#login">Log in</a> to post and comment.</p>
    </section>`}

    <div class="posts-feed">${feed}</div>`;

  document.getElementById('cat-filter').addEventListener('change', e => {
    renderHome(Number(e.target.value));
  });
  const submitBtn = document.getElementById('submit-post-btn');
  if (submitBtn) submitBtn.addEventListener('click', submitPost);

  const imageInput = document.getElementById('cp-image');
  const attachBtn = app().querySelector('.attach-image-btn');
  if (imageInput && attachBtn) {
    const originalHTML = attachBtn.innerHTML;

    attachBtn.addEventListener('click', e => {
      if (imageInput.files && imageInput.files.length > 0) {
        e.preventDefault();
        imageInput.value = '';
        imageInput.dispatchEvent(new Event('change'));
      }
    });

    imageInput.addEventListener('change', () => {
      if (imageInput.files && imageInput.files.length > 0) {
        attachBtn.style.background = '#16a34a';
        attachBtn.style.color = '#fff';
        attachBtn.style.borderColor = '#16a34a';
        attachBtn.textContent = '✓ Image Added';
      } else {
        attachBtn.style.background = '';
        attachBtn.style.color = '';
        attachBtn.style.borderColor = '';
        attachBtn.innerHTML = originalHTML;
      }
    });
  }

  app().querySelectorAll('[data-post-link]').forEach(el => {
    el.addEventListener('click', () => navigate('#post?id=' + el.getAttribute('data-post-link')));
  });
}

async function submitPost() {
  const title = document.getElementById('cp-title').value.trim();
  const content = document.getElementById('cp-content').value.trim();
  const checked = [...app().querySelectorAll('input[name="cp-cat"]:checked')].map(c => c.value);

  if (!title || !content) {
    showToast('Title and content are required', 'error');
    return;
  }
  if (checked.length === 0) {
    showToast('Select at least one category', 'error');
    return;
  }

  let imagePath = '';
  const fileInput = document.getElementById('cp-image');
  if (fileInput && fileInput.files && fileInput.files[0]) {
    const fd = new FormData();
    fd.append('image', fileInput.files[0]);
    let up;
    try {
      up = await API.postForm('/api/upload', fd);
    } catch (e) {
      up = { ok: false };
    }
    if (!up || !up.ok) {
      showToast((up && up.error) || 'Image upload failed', 'error');
      return;
    }
    imagePath = up.url;
  }

  send({
    type: 'posts.create',
    title,
    content,
    category_ids: checked.map(Number),
    image_path: imagePath,
  });

  document.getElementById('cp-title').value = '';
  document.getElementById('cp-content').value = '';
  if (fileInput) {
    fileInput.value = '';
    fileInput.dispatchEvent(new Event('change'));
  }
  app().querySelectorAll('input[name="cp-cat"]:checked').forEach(c => (c.checked = false));
  showToast('Post created!', 'success');
}

export async function renderPost(postID) {
  if (!postID) {
    navigate('#home');
    return;
  }
  app().innerHTML = `<div class="loading">Loading post…</div>`;

  const res = await request({ type: 'posts.get', post_id: Number(postID) }, 'posts.detail');
  if (!res || !res.post) {
    if (isOpen()) {
      navigate('#error?code=404');
    } else {
      showToast('Connection lost — reconnecting…', 'error');
      navigate('#home');
    }
    return;
  }

  const p = res.post;
  currentPostID = p.ID;
  const comments = Array.isArray(res.comments) ? res.comments : [];
  const loggedIn = getState().loggedIn;
  const img = p.ImagePath
    ? `<div class="post-image-wrapper"><img src="${esc(p.ImagePath)}" alt="Post image" class="post-image" /></div>`
    : '';

  const isOwner = loggedIn && getState().userID === p.UserID;

  const commentForm = loggedIn
    ? `<div class="add-comment-form">
         <div class="comment-input-wrapper">
           <input type="text" id="comment-input" name="content" class="comment-input" placeholder="Write a comment..." maxlength="300"></textarea>
           <button type="button" id="comment-btn" class="comment-submit-btn">Post Comment</button>
         </div>
       </div>`
    : `<p class="no-comments-msg">Login to comment.</p>`;

  const commentList = comments.length
    ? comments.map(commentCard).join('')
    : `<p class="no-comments-msg">No comments yet.</p>`;

  app().innerHTML = `
    <button class="back-btn" id="back-btn">← Back</button>
    <div class="post-detail">
      <div class="post-header">
        <div class="post-author">
          <div class="post-author-avatar">${firstChar(p.Username)}</div>
          <div class="post-author-info"><h4>${esc(p.Username)}</h4><span>${esc(timeAgo(p.CreatedAtRaw))}</span></div>
        </div>
        ${isOwner ? `<button type="button" id="delete-post-btn" class="delete-post-btn" title="Delete post">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="pointer-events:none;width:18px;height:18px;">
            <path stroke-linecap="round" stroke-linejoin="round" d="M14.74 9l-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 013.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 00-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 00-7.5 0"/>
          </svg>
        </button>` : ''}
      </div>
      <h3 class="post-title">${esc(p.Title)}</h3>
      ${img}
      <p class="post-content">${esc(p.Content)}</p>
      <input type="checkbox" id="comments-toggle" class="comments-toggle-checkbox" checked />
      <div class="post-actions">
        <button type="button" class="action-btn ${res.user_liked ? 'active' : ''}" id="like-btn" ${loggedIn ? '' : 'disabled'}>${ICON.like} <span>${p.LikeCount}</span></button>
        <button type="button" class="action-btn ${res.user_disliked ? 'active' : ''}" id="dislike-btn" ${loggedIn ? '' : 'disabled'}>${ICON.dislike} <span>${p.DislikeCount}</span></button>
        <label for="comments-toggle" class="action-btn comment-toggle-btn">${ICON.comment} <span>${p.CommentCount} Comments</span></label>
      </div>
      <div class="comments-section">
        <h3>Comments</h3>
        ${commentForm}
        <div class="comments-list">${commentList}</div>
      </div>
    </div>`;

  document.getElementById('back-btn').addEventListener('click', () => goBack());

  const commentsList = document.querySelector('.comments-list');
  if (commentsList) {
    commentsList.addEventListener('click', e => {
      const likeBtn = e.target.closest('[data-comment-like]');
      const dislikeBtn = e.target.closest('[data-comment-dislike]');
      const deleteBtn = e.target.closest('[data-comment-delete]');

      if (likeBtn) {
        if (!getState().loggedIn) return;
        send({ type: 'comments.like', comment_id: Number(likeBtn.dataset.commentLike) });
        const item = likeBtn.closest('.comment-item');
        const db = item.querySelector('[data-comment-dislike]');
        const wasActive = likeBtn.classList.contains('active-like');
        likeBtn.classList.toggle('active-like', !wasActive);
        if (db) db.classList.remove('active-dislike');
      } else if (dislikeBtn) {
        if (!getState().loggedIn) return;
        send({ type: 'comments.dislike', comment_id: Number(dislikeBtn.dataset.commentDislike) });
        const item = dislikeBtn.closest('.comment-item');
        const lb = item.querySelector('[data-comment-like]');
        const wasActive = dislikeBtn.classList.contains('active-dislike');
        dislikeBtn.classList.toggle('active-dislike', !wasActive);
        if (lb) lb.classList.remove('active-like');
      } else if (deleteBtn) {
        const id = Number(deleteBtn.dataset.commentDelete);
        showDeleteModal(() => send({ type: 'comments.delete', comment_id: id }), 'Are you sure you want to delete this comment?');
      }
    });
  }

  if (loggedIn) {
    document.getElementById('like-btn').addEventListener('click', () => {
      send({ type: 'posts.like', post_id: p.ID });
      const lb = document.getElementById('like-btn');
      const db = document.getElementById('dislike-btn');
      const wasActive = lb.classList.contains('active');
      lb.classList.toggle('active', !wasActive);
      db.classList.remove('active');
    });
    document.getElementById('dislike-btn').addEventListener('click', () => {
      send({ type: 'posts.dislike', post_id: p.ID });
      const lb = document.getElementById('like-btn');
      const db = document.getElementById('dislike-btn');
      const wasActive = db.classList.contains('active');
      db.classList.toggle('active', !wasActive);
      lb.classList.remove('active');
    });
    document.getElementById('comment-btn').addEventListener('click', () => {
      const input = document.getElementById('comment-input');
      const content = input.value.trim();
      if (!content) {
        showToast('Comment cannot be empty', 'error');
        return;
      }
      send({ type: 'comments.create', post_id: p.ID, content });
      input.value = '';
    });

    if (isOwner) {
      const deleteBtn = document.getElementById('delete-post-btn');
      if (deleteBtn) {
        deleteBtn.addEventListener('click', e => {
          e.stopPropagation();
          showDeleteModal(() => doDeletePost(p.ID));
        });
      }
    }
  }
}

function showDeleteModal(onConfirm, message = 'Are you sure you want to delete this post?') {
  const overlay = document.createElement('div');
  overlay.style.cssText = `
    position:fixed;top:0;left:0;width:100%;height:100%;
    background:rgba(0,0,0,0.5);display:flex;
    align-items:center;justify-content:center;z-index:99999;
  `;

  overlay.innerHTML = `
    <div style="
      background:#fff;
      border-radius:16px;
      padding:28px 32px;
      max-width:380px;
      width:90%;
      box-shadow:0 20px 60px rgba(0,0,0,0.3);
      position:relative;
      z-index:100000;
    ">
      <p style="
        font-size:16px;
        font-weight:600;
        color:#333;
        margin:0 0 24px;
        text-align:center;
        line-height:1.5;
      ">${esc(message)}</p>
      <div style="display:flex;gap:12px;justify-content:flex-end;">
        <button id="modal-cancel-btn" style="
          padding:9px 20px;
          border-radius:9px;
          border:1px solid #ddd;
          background:#f5f5f5;
          color:#555;
          font-size:14px;
          font-weight:600;
          cursor:pointer;
          font-family:inherit;
        ">Cancel</button>
        <button id="modal-confirm-btn" style="
          padding:9px 20px;
          border-radius:9px;
          border:none;
          background:#e53e3e;
          color:#fff;
          font-size:14px;
          font-weight:600;
          cursor:pointer;
          font-family:inherit;
        ">Delete</button>
      </div>
    </div>`;

  document.body.appendChild(overlay);

  overlay.querySelector('#modal-cancel-btn').addEventListener('click', () => overlay.remove());
  overlay.addEventListener('click', e => { if (e.target === overlay) overlay.remove(); });
  overlay.querySelector('#modal-confirm-btn').addEventListener('click', () => {
    overlay.remove();
    onConfirm();
  });
}

async function doDeletePost(postID) {
  deletingPostID = postID;
  try {
    const res = await fetch(`/api/posts/${postID}`, { method: 'DELETE' });
    const data = await res.json();
    if (data.ok) {
      navigate('#home');
      showToast('Post deleted', 'success');
    } else {
      deletingPostID = 0;
      showToast(data.error || 'Could not delete post', 'error');
    }
  } catch {
    deletingPostID = 0;
    showToast('Network error', 'error');
  }
}

const TRASH_ICON = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="pointer-events:none;">
  <path stroke-linecap="round" stroke-linejoin="round" d="M14.74 9l-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 013.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 00-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 00-7.5 0"/>
</svg>`;

function commentCard(c) {
  const state = getState();
  const loggedIn = state.loggedIn;
  const isOwner = loggedIn && state.userID === c.UserID;

  const deleteBtn = isOwner
    ? `<div class="comment-header-right">
         <button type="button" class="delete-comment-btn" data-comment-delete="${c.ID}" title="Delete comment">${TRASH_ICON}</button>
       </div>`
    : '';

  return `
    <div class="comment-item" data-comment-id="${c.ID}">
      <div class="comment-header">
        <div class="comment-avatar">${firstChar(c.Username)}</div>
        <div>
          <div class="comment-username">${esc(c.Username)}</div>
          <div class="comment-time">${esc(timeAgo(c.CreatedAtRaw))}</div>
        </div>
        ${deleteBtn}
      </div>
      <div class="comment-content">${esc(c.Content)}</div>
      <div class="comment-reactions">
        <button type="button" class="comment-reaction-btn ${c.UserLiked ? 'active-like' : ''}" data-comment-like="${c.ID}" ${loggedIn ? '' : 'disabled'}>
          ${ICON.like} <span class="comment-reaction-count">${c.Likes || 0}</span>
        </button>
        <button type="button" class="comment-reaction-btn ${c.UserDisliked ? 'active-dislike' : ''}" data-comment-dislike="${c.ID}" ${loggedIn ? '' : 'disabled'}>
          ${ICON.dislike} <span class="comment-reaction-count">${c.Dislikes || 0}</span>
        </button>
      </div>
    </div>`;
}

export function handleNewPost(msg) {
  const post = msg && msg.post;
  if (!post) return;
  const feed = document.querySelector('.posts-feed');
  if (!feed) return;
  if (currentCategory > 0 && !(post.Categories || []).includes(currentCategoryName)) return;

  const empty = feed.querySelector('.no-posts');
  if (empty) empty.remove();

  feed.insertAdjacentHTML('afterbegin', postCard(post));
  const el = feed.querySelector(`[data-post-link="${post.ID}"]`);
  if (el) el.addEventListener('click', () => navigate('#post?id=' + post.ID));
}

function bumpCommentCount(delta) {
  const label = document.querySelector('.comment-toggle-btn span');
  if (!label) return;
  const n = Math.max(0, (parseInt(label.textContent, 10) || 0) + delta);
  label.textContent = `${n} Comments`;
}

export function handleNewComment(msg) {
  const c = msg && msg.comment;
  if (!c || !msg.post_id || currentPostID !== msg.post_id) return;
  const list = document.querySelector('.comments-list');
  if (!list) return;
  const none = list.querySelector('.no-comments-msg');
  if (none) none.remove();
  list.insertAdjacentHTML('beforeend', commentCard(c));
  bumpCommentCount(1);
}

export function handleCommentReacted(msg) {
  if (!msg || !msg.comment_id) return;
  const item = document.querySelector(`.comment-item[data-comment-id="${msg.comment_id}"]`);
  if (!item) return;
  const likeCount = item.querySelector('[data-comment-like] .comment-reaction-count');
  const dislikeCount = item.querySelector('[data-comment-dislike] .comment-reaction-count');
  if (likeCount) likeCount.textContent = msg.like_count;
  if (dislikeCount) dislikeCount.textContent = msg.dislike_count;
}

export function handleCommentDeleted(msg) {
  if (!msg || !msg.comment_id) return;
  const item = document.querySelector(`.comment-item[data-comment-id="${msg.comment_id}"]`);
  if (!item) return;
  item.remove();
  bumpCommentCount(-1);
  const list = document.querySelector('.comments-list');
  if (list && !list.querySelector('.comment-item')) {
    list.innerHTML = `<p class="no-comments-msg">No comments yet.</p>`;
  }
}

export function handlePostDeleted(msg) {
  if (!msg || !msg.post_id) return;
  const card = document.querySelector(`[data-post-link="${msg.post_id}"]`);
  if (card) card.remove();
  if (currentPostID === msg.post_id) {
    const weDeleted = deletingPostID === msg.post_id;
    deletingPostID = 0;
    if (!weDeleted) {
      navigate('#home');
      showToast('This post was deleted', 'error');
    }
  }
}

export function handlePostLiked(msg) {
  if (!msg || !msg.post_id) return;

  const card = document.querySelector(`[data-post-link="${msg.post_id}"]`);
  if (card) {
    const lc = card.querySelector('.like-count');
    const dc = card.querySelector('.dislike-count');
    if (lc) lc.textContent = msg.like_count;
    if (dc) dc.textContent = msg.dislike_count;
  }

  if (currentPostID === msg.post_id) {
    const lb = document.querySelector('#like-btn span');
    const db = document.querySelector('#dislike-btn span');
    if (lb) lb.textContent = msg.like_count;
    if (db) db.textContent = msg.dislike_count;
  }
}