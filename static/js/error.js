import { goBack } from './router.js';

const ERRORS = {
  400: { emoji: '⚠️', title: 'Bad Request!', message: "Sorry, we couldn't understand your request. There seems to be an error in the data sent." },
  401: { emoji: '🔒', title: 'Unauthorized!', message: 'You need to be logged in to view this page. Please sign in and try again.' },
  403: { emoji: '⛔', title: 'Access Forbidden!', message: "Sorry, you don't have permission to access this page." },
  404: { emoji: '🔍', title: 'Page Not Found!', message: "Sorry, the page you're looking for doesn't exist. It may have been deleted or moved." },
  405: { emoji: '🚫', title: 'Method Not Allowed!', message: 'Sorry, the request method used is not allowed for this resource.' },
  413: { emoji: '📦', title: 'Payload Too Large!', message: 'Sorry, the data you tried to send is too large. Please reduce the size and try again.' },
  429: { emoji: '⏳', title: 'Too Many Requests!', message: "You're doing that too fast. Please slow down and try again in a moment." },
  500: { emoji: '💥', title: 'Internal Server Error!', message: "Sorry, something went wrong on our server. Please try again later." },
  503: { emoji: '🔌', title: 'Service Unavailable!', message: 'Sorry, the service is temporarily unavailable. Please try again in a few moments.' },
};

export function renderError(code) {
  const c = parseInt(code, 10) || 500;
  const e = ERRORS[c] || { emoji: '❗', title: 'Error!', message: 'An unexpected error occurred.' };

  const app = document.getElementById('app');
  if (!app) return;
  app.innerHTML = `
    <div class="error-page">
      <div class="error-card">
        <div class="error-emoji">${e.emoji}</div>
        <div class="error-code">${c}</div>
        <div class="error-title">${e.title}</div>
        <p class="error-msg">${e.message}</p>
        <button type="button" class="error-back-btn" id="error-back-btn">← Go Back</button>
      </div>
    </div>`;

  document.getElementById('error-back-btn').addEventListener('click', () => goBack());
}
