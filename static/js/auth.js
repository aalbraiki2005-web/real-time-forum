import { navigate } from './router.js';
import { showToast, applyAuth, waitAuthReady, getState } from './app.js';
import { reconnect, send } from './ws.js';

const app = () => document.getElementById('app');

function postJSON(url, body) {
  return fetch(url, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }).then(r => r.json());
}

export function renderLogin() {
  app().className = 'app-main no-sidebar';
  app().innerHTML = `
    <div class="auth-page">
      <div class="auth-container">

        <!-- Left blue welcome panel -->
        <div class="auth-welcome">
          <h1>Hello,<br/>Welcome!</h1>
          <p>Don't have an account?</p>
          <a href="#register" class="auth-switch-btn">Register</a>
        </div>

        <!-- Right white form panel -->
        <div class="auth-form-panel">
          <h2>Login</h2>
          <div class="auth-error" id="auth-err" style="display:none"></div>

          <div class="input-group">
            <input type="text" id="login-user" class="auth-input"
                   placeholder="Username or email" autocomplete="username"/>
            <span class="input-icon">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none"
                   viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                <path stroke-linecap="round" stroke-linejoin="round"
                      d="M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.5 20.25a8.25 8.25 0 0116.5 0"/>
              </svg>
            </span>
          </div>

          <div class="input-group">
            <input type="password" id="login-pass" class="auth-input"
                   placeholder="Password" autocomplete="current-password"/>
            <span class="input-icon">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none"
                   viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                <path stroke-linecap="round" stroke-linejoin="round"
                      d="M16.5 10.5V6.75a4.5 4.5 0 00-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z"/>
              </svg>
            </span>
          </div>

          <button class="auth-btn" id="login-btn">Login</button>

          <div class="social-divider">or continue with</div>

          <div class="social-btns">
            <button class="social-btn" id="guest-btn">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none"
                   viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                <path stroke-linecap="round" stroke-linejoin="round"
                      d="M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.501 20.118a7.5 7.5 0 0114.998 0"/>
              </svg>
              <span>Guest</span>
            </button>
            <a href="/auth/google" class="social-btn social-google">
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
                <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
                <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l3.66-2.84z"/>
                <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
              </svg>
              <span>Google</span>
            </a>
            <a href="/auth/github" class="social-btn social-github">
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
                <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0024 12c0-6.63-5.37-12-12-12z"/>
              </svg>
              <span>GitHub</span>
            </a>
          </div>
        </div>

      </div>
    </div>
  `;

  document.getElementById('login-btn').addEventListener('click', doLogin);
  document.getElementById('login-pass').addEventListener('keydown', e => {
    if (e.key === 'Enter') document.getElementById('login-btn').click();
  });

  document.getElementById('guest-btn')?.addEventListener('click', async () => {
    try {
      await postJSON('/api/guest', {});
    } catch (e) {
    }
    const ready = waitAuthReady();
    await reconnect();
    await ready;
    navigate('#home');
  });
}

async function doLogin() {
  const username = document.getElementById('login-user').value.trim();
  const password = document.getElementById('login-pass').value;
  const err = document.getElementById('auth-err');
  err.style.display = 'none';

  let res;
  try {
    res = await postJSON('/api/login', { username, password });
  } catch (e) {
    res = { ok: false, error: 'Network error' };
  }
  if (!res.ok) {
    err.textContent = res.error || 'Login failed';
    err.style.display = 'block';
    return;
  }

  const ready = waitAuthReady();
  await reconnect();
  await ready;

  if (getState().loggedIn) {
    navigate('#home');
  } else {
    err.textContent = 'Login failed';
    err.style.display = 'block';
  }
}

export function renderRegister() {
  app().className = 'app-main no-sidebar';
  app().innerHTML = `
    <div class="auth-page">
      <div class="auth-container">

        <!-- Left white form panel -->
        <div class="auth-form-panel">
          <h2>Register</h2>
          <div class="auth-error" id="auth-err" style="display:none"></div>

          <div class="input-row">
            <div class="input-group">
              <input type="text" id="reg-first" class="auth-input"
                     placeholder="First name" autocomplete="given-name"/>
              <span class="input-icon">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.5 20.25a8.25 8.25 0 0116.5 0"/>
                </svg>
              </span>
            </div>
            <div class="input-group">
              <input type="text" id="reg-last" class="auth-input"
                     placeholder="Last name" autocomplete="family-name"/>
              <span class="input-icon">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.5 20.25a8.25 8.25 0 0116.5 0"/>
                </svg>
              </span>
            </div>
          </div>

          <div class="input-group">
            <input type="text" id="reg-user" class="auth-input"
                   placeholder="Nickname" autocomplete="username"/>
            <span class="input-icon">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.501 20.118a7.5 7.5 0 0114.998 0"/>
              </svg>
            </span>
          </div>

          <div class="input-group">
            <input type="email" id="reg-email" class="auth-input"
                   placeholder="Email" autocomplete="email"/>
            <span class="input-icon">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                <path stroke-linecap="round" stroke-linejoin="round" d="M21.75 6.75v10.5a2.25 2.25 0 01-2.25 2.25h-15a2.25 2.25 0 01-2.25-2.25V6.75m19.5 0A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25m19.5 0v.243a2.25 2.25 0 01-1.07 1.916l-7.5 4.615a2.25 2.25 0 01-2.36 0L3.32 8.91a2.25 2.25 0 01-1.07-1.916V6.75"/>
              </svg>
            </span>
          </div>

          <div class="input-row">
            <div class="input-group">
              <input type="number" id="reg-age" class="auth-input"
                     placeholder="Age" min="1" max="150"/>
              <span class="input-icon">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M6.75 3v2.25M17.25 3v2.25M3 18.75V7.5a2.25 2.25 0 012.25-2.25h13.5A2.25 2.25 0 0121 7.5v11.25m-18 0A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75m-18 0v-7.5A2.25 2.25 0 015.25 9h13.5A2.25 2.25 0 0121 11.25v7.5"/>
                </svg>
              </span>
            </div>
            <div class="input-group">
              <select id="reg-gender" class="auth-input">
                <option value="" disabled selected>Gender</option>
                <option value="male">M</option>
                <option value="female">F</option>
              </select>
              <span class="input-icon">
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 8.25l-7.5 7.5-7.5-7.5"/>
                </svg>
              </span>
            </div>
          </div>

          <div class="input-group">
            <input type="password" id="reg-pass" class="auth-input"
                   placeholder="Password" autocomplete="new-password"/>
            <span class="input-icon">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 00-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z"/>
              </svg>
            </span>
          </div>

          <button class="auth-btn" id="reg-btn">Register</button>
        </div>

        <!-- Right blue welcome panel -->
        <div class="auth-welcome auth-welcome-right">
          <h1>Welcome<br/>Back!</h1>
          <p>Already have an account?</p>
          <a href="#login" class="auth-switch-btn">Login</a>
        </div>

      </div>
    </div>
  `;

  document.getElementById('reg-btn').addEventListener('click', doRegister);
}

async function doRegister() {
  const nickname = document.getElementById('reg-user').value.trim();
  const first_name = document.getElementById('reg-first').value.trim();
  const last_name = document.getElementById('reg-last').value.trim();
  const age = parseInt(document.getElementById('reg-age').value, 10);
  const gender = document.getElementById('reg-gender').value;
  const email = document.getElementById('reg-email').value.trim();
  const password = document.getElementById('reg-pass').value;
  const err = document.getElementById('auth-err');
  err.style.display = 'none';

  if (!first_name || !last_name) {
    err.textContent = 'First name and last name are required';
    err.style.display = 'block';
    return;
  }
  if (!age || age < 1 || age > 150) {
    err.textContent = 'Please enter a valid age';
    err.style.display = 'block';
    return;
  }
  if (!gender) {
    err.textContent = 'Please select a gender';
    err.style.display = 'block';
    return;
  }

  let res;
  try {
    res = await postJSON('/api/register', {
      nickname, age, gender, first_name, last_name, email, password,
    });
  } catch (e) {
    res = { ok: false, error: 'Network error' };
  }
  if (!res.ok) {
    err.textContent = res.error || 'Registration failed';
    err.style.display = 'block';
    return;
  }

  showToast('Account created! Please log in.', 'success');
  navigate('#login');
}

export async function doLogout() {
  try {
    await postJSON('/api/logout', {});
  } catch (e) {
  }
  send({ type: 'auth.logout' });
  applyAuth({ ok: false });
  navigate('#login');
}
