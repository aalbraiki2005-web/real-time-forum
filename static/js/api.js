const BASE = '';

const API = {
  postForm(url, fd) {
    return fetch(BASE + url, {
      method: 'POST',
      credentials: 'include',
      body: fd,
    }).then(r => r.json());
  },
};

export default API;
