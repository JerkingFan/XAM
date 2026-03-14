(function () {
  'use strict';

  function getToken() {
    return localStorage.getItem('access_token') || '';
  }

  function apiHeaders() {
    var t = getToken();
    return { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + t };
  }

  function getApiUrl(path) {
    return (window.location.origin || '') + path;
  }

  var state = {
    chats: [],
    filteredChats: [],
    currentChatId: null,
    currentChatName: null,
    messages: [],
    ws: null,
    userId: localStorage.getItem('user_id') || ''
  };

  function redirectToLogin() {
    if (!getToken()) {
      window.location.href = 'login.html?next=chats.html';
      return true;
    }
    return false;
  }

  function loadChats() {
    var list = document.getElementById('chats-list');
    var loading = document.getElementById('chats-loading');
    var empty = document.getElementById('chats-empty');

    fetch(getApiUrl('/chats'), { headers: apiHeaders() })
      .then(function (r) {
        if (r.status === 401) {
          redirectToLogin();
          return [];
        }
        return r.json();
      })
      .then(function (data) {
        loading.style.display = 'none';
        state.chats = Array.isArray(data) ? data : [];
        state.filteredChats = state.chats.slice();
        renderChatsList();
        if (state.chats.length === 0) empty.style.display = 'block';
        else empty.style.display = 'none';
      })
      .catch(function () {
        loading.textContent = 'Ошибка загрузки';
        empty.style.display = 'block';
      });
  }

  function renderChatsList() {
    var list = document.getElementById('chats-list');
    var loading = document.getElementById('chats-loading');
    var empty = document.getElementById('chats-empty');

    [].slice.call(list.querySelectorAll('.chat-item')).forEach(function (el) {
      if (el.id && el.id.startsWith('chat-item-')) el.remove();
    });
    if (list.querySelector('.chats-loading')) list.querySelector('.chats-loading').style.display = 'none';

    document.getElementById('chats-empty').style.display = state.filteredChats.length === 0 ? 'block' : 'none';

    state.filteredChats.forEach(function (chat) {
      var item = document.createElement('div');
      item.className = 'chat-item' + (state.currentChatId === chat.id ? ' active' : '');
      item.id = 'chat-item-' + chat.id;
      var name = (chat.name || 'Чат').trim() || 'Без названия';
      var letter = name.charAt(0).toUpperCase();
      var dateStr = chat.updated_at ? formatChatDate(chat.updated_at) : '';
      item.innerHTML =
        '<div class="chat-avatar">' + escapeHtml(letter) + '</div>' +
        '<div class="chat-info">' +
          '<div class="chat-name">' + escapeHtml(name) + '</div>' +
          '<div class="chat-preview">' + (chat.is_group ? 'Группа' : '') + '</div>' +
        '</div>' +
        '<div class="chat-meta">' + escapeHtml(dateStr) + '</div>';
      item.dataset.chatId = chat.id;
      item.dataset.chatName = name;
      item.addEventListener('click', function () {
        selectChat(chat.id, name);
      });
      list.appendChild(item);
    });

    if (state.filteredChats.length === 0 && !list.querySelector('.chats-loading')) {
      empty.style.display = 'block';
    }
  }

  function formatChatDate(s) {
    if (!s) return '';
    var d = new Date(s);
    var now = new Date();
    var today = now.toDateString();
    var yesterday = new Date(now);
    yesterday.setDate(yesterday.getDate() - 1);
    if (d.toDateString() === today) return d.toLocaleTimeString('ru', { hour: '2-digit', minute: '2-digit' });
    if (d.toDateString() === yesterday.toDateString()) return 'Вчера';
    return d.toLocaleDateString('ru', { day: 'numeric', month: 'short' });
  }

  function escapeHtml(s) {
    if (!s) return '';
    var div = document.createElement('div');
    div.textContent = s;
    return div.innerHTML;
  }

  function selectChat(chatId, chatName) {
    state.currentChatId = chatId;
    state.currentChatName = chatName;
    state.messages = [];

    document.getElementById('chat-placeholder').style.display = 'none';
    var active = document.getElementById('chat-active');
    active.style.display = 'flex';
    active.style.flexDirection = 'column';
    document.getElementById('chat-header').textContent = chatName;

    var area = document.getElementById('messages-area');
    area.innerHTML = '<div class="messages-loading">Загрузка...</div>';

    fetch(getApiUrl('/chats/' + chatId + '/messages'), { headers: apiHeaders() })
      .then(function (r) {
        if (r.status === 401) {
          redirectToLogin();
          return [];
        }
        return r.json();
      })
      .then(function (data) {
        area.innerHTML = '';
        state.messages = Array.isArray(data) ? data : [];
        state.messages.reverse();
        state.messages.forEach(function (m) {
          appendMessageEl(area, m);
        });
        area.scrollTop = area.scrollHeight;
        connectWsAndSubscribe(chatId);
      })
      .catch(function () {
        area.innerHTML = '<div class="messages-error">Не удалось загрузить сообщения</div>';
      });

    renderChatsList();
  }

  function appendMessageEl(container, msg) {
    var div = document.createElement('div');
    var isOut = msg.sender_id === state.userId;
    div.className = 'message ' + (isOut ? 'outgoing' : 'incoming');
    var timeStr = msg.created_at ? new Date(msg.created_at).toLocaleTimeString('ru', { hour: '2-digit', minute: '2-digit' }) : '';
    div.innerHTML = escapeHtml(msg.content || '') + '<div class="message-time">' + escapeHtml(timeStr) + '</div>';
    container.appendChild(div);
  }

  function connectWsAndSubscribe(chatId) {
    if (state.ws && state.ws.readyState === WebSocket.OPEN) {
      state.ws.send(JSON.stringify({ type: 'unsubscribe', chat_id: state.currentChatId }));
    }

    var protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    var url = protocol + '//' + window.location.host + '/ws?token=' + encodeURIComponent(getToken());
    var ws = new WebSocket(url);
    state.ws = ws;

    ws.onopen = function () {
      ws.send(JSON.stringify({ type: 'subscribe', chat_id: chatId }));
    };

    ws.onmessage = function (ev) {
      try {
        var msg = JSON.parse(ev.data);
        if (msg.chat_id === state.currentChatId) {
          var area = document.getElementById('messages-area');
          appendMessageEl(area, {
            sender_id: msg.sender_id,
            content: msg.content,
            created_at: msg.created_at || new Date().toISOString()
          });
          area.scrollTop = area.scrollHeight;
        }
      } catch (_) {}
    };

    ws.onclose = function () { state.ws = null; };
    ws.onerror = function () { state.ws = null; };
  }

  function sendMessage() {
    var input = document.getElementById('message-input');
    var text = (input.value || '').trim();
    if (!text || !state.ws || state.ws.readyState !== WebSocket.OPEN) {
      if (text && (!state.ws || state.ws.readyState !== WebSocket.OPEN)) {
        connectWsAndSubscribe(state.currentChatId);
        setTimeout(function () { sendMessage(); }, 300);
      }
      return;
    }
    state.ws.send(JSON.stringify({
      type: 'message',
      chat_id: state.currentChatId,
      content: text
    }));
    input.value = '';
  }

  function searchChats() {
    var q = (document.getElementById('search-chats').value || '').trim().toLowerCase();
    if (!q) {
      state.filteredChats = state.chats.slice();
    } else {
      state.filteredChats = state.chats.filter(function (c) {
        return (c.name || '').toLowerCase().indexOf(q) !== -1;
      });
    }
    renderChatsList();
  }

  function openNewChatModal() {
    document.getElementById('modal-new-chat').style.display = 'flex';
    document.getElementById('new-chat-name').value = '';
    document.getElementById('new-chat-name').focus();
  }

  function closeNewChatModal() {
    document.getElementById('modal-new-chat').style.display = 'none';
  }

  var searchUsersTimer = null;
  function searchUsers() {
    var q = (document.getElementById('search-users').value || '').trim();
    var resultsEl = document.getElementById('users-search-results');
    resultsEl.innerHTML = '<div class="users-search-empty">Загрузка...</div>';
    var url = getApiUrl('/users/search');
    if (q.length > 0) url += '?q=' + encodeURIComponent(q);
    fetch(url, { headers: apiHeaders() })
      .then(function (r) {
        if (r.status === 401) {
          redirectToLogin();
          return [];
        }
        return r.text().then(function (text) {
          try { return JSON.parse(text); } catch (_) { return []; }
        });
      })
      .then(function (list) {
        if (!Array.isArray(list)) list = [];
        var me = state.userId;
        list = list.filter(function (u) { return u.id && u.id !== me; });
        renderUserResults(list);
      })
      .catch(function (e) {
        resultsEl.innerHTML = '<div class="users-search-empty">Ошибка: ' + (e.message || 'нет связи с сервером') + '</div>';
      });
  }

  function syncProfile() {
    var email = localStorage.getItem('user_email') || '';
    if (!email) {
      alert('Сначала войди в аккаунт (email сохранится при входе).');
      return;
    }
    var btn = document.getElementById('btn-sync-profile');
    btn.disabled = true;
    btn.textContent = 'Отправка...';
    fetch(getApiUrl('/users/me'), {
      method: 'POST',
      headers: apiHeaders(),
      body: JSON.stringify({ email: email, display_name: email.split('@')[0] })
    })
      .then(function (r) {
        return r.json().catch(function () { return {}; });
      })
      .then(function (data) {
        btn.disabled = false;
        btn.textContent = 'Добавить себя в поиск';
        if (data.error) {
          alert('Ошибка: ' + (data.message || data.error) + (data.hint ? '\n\n' + data.hint : ''));
        } else {
          searchUsers();
        }
      })
      .catch(function () {
        btn.disabled = false;
        btn.textContent = 'Добавить себя в поиск';
        alert('Ошибка сети');
      });
  }

  function renderUserResults(list) {
    var resultsEl = document.getElementById('users-search-results');
    if (list.length === 0) {
      resultsEl.innerHTML = '<div class="users-search-empty">Никого не найдено. Зарегистрируй второй аккаунт и зайди с него — он появится здесь. Или нажми «Добавить себя в поиск».</div>';
      return;
    }
    resultsEl.innerHTML = '';
    list.forEach(function (u) {
      var row = document.createElement('div');
      row.className = 'user-row';
      var name = (u.display_name || u.email || 'Без имени').trim();
      row.innerHTML =
        '<div class="user-row-info">' +
          '<div class="user-row-name">' + escapeHtml(name) + '</div>' +
          (u.email ? '<div class="user-row-email">' + escapeHtml(u.email) + '</div>' : '') +
        '</div>' +
        '<button type="button" class="btn btn-write">Написать</button>';
      row.querySelector('.btn-write').addEventListener('click', function () {
        startChatWithUser(u);
      });
      resultsEl.appendChild(row);
    });
  }

  function startChatWithUser(user) {
    var name = (user.display_name || user.email || 'Диалог').trim();
    fetch(getApiUrl('/chats'), {
      method: 'POST',
      headers: apiHeaders(),
      body: JSON.stringify({
        name: name,
        is_group: false,
        user_ids: [user.id]
      })
    })
      .then(function (r) {
        return r.text().then(function (text) {
          var data = null;
          try { data = JSON.parse(text); } catch (_) {}
          if (!r.ok) {
            alert('Ошибка: ' + (data && data.message ? data.message : text || r.status));
            return null;
          }
          if (r.status === 401) {
            redirectToLogin();
            return null;
          }
          return data;
        });
      })
      .then(function (chat) {
        if (chat && chat.id) {
          var idx = state.chats.findIndex(function (c) { return c.id === chat.id; });
          if (idx === -1) state.chats.unshift(chat);
          else state.chats.splice(idx, 1), state.chats.unshift(chat);
          state.filteredChats = state.chats.slice();
          renderChatsList();
          selectChat(chat.id, chat.name || name);
        }
      })
      .catch(function (e) {
        alert('Ошибка сети: ' + (e.message || 'Не удалось начать диалог'));
      });
  }

  function createChat() {
    var name = (document.getElementById('new-chat-name').value || '').trim() || 'Новый чат';
    fetch(getApiUrl('/chats'), {
      method: 'POST',
      headers: apiHeaders(),
      body: JSON.stringify({ name: name, is_group: false, user_ids: [] })
    })
      .then(function (r) {
        return r.text().then(function (text) {
          var data = null;
          try { data = JSON.parse(text); } catch (_) {}
          if (!r.ok) {
            alert('Ошибка: ' + (data && data.message ? data.message : text || r.status));
            return null;
          }
          if (r.status === 401) { redirectToLogin(); return null; }
          return data;
        });
      })
      .then(function (chat) {
        closeNewChatModal();
        if (chat && chat.id) {
          state.chats.unshift(chat);
          state.filteredChats = state.chats.slice();
          renderChatsList();
          selectChat(chat.id, chat.name || name);
        }
      })
      .catch(function (e) {
        alert('Ошибка: ' + (e.message || 'Не удалось создать чат'));
      });
  }

  // ——— init ———
  if (redirectToLogin()) return;

  document.getElementById('search-chats').addEventListener('input', searchChats);
  document.getElementById('search-chats').addEventListener('keyup', searchChats);

  document.getElementById('search-users').addEventListener('input', function () {
    clearTimeout(searchUsersTimer);
    searchUsersTimer = setTimeout(searchUsers, 300);
  });
  document.getElementById('search-users').addEventListener('focus', function () {
    searchUsers();
  });
  document.getElementById('btn-sync-profile').addEventListener('click', syncProfile);

  document.querySelector('.btn-new-chat').addEventListener('click', openNewChatModal);
  document.getElementById('modal-cancel').addEventListener('click', closeNewChatModal);
  document.getElementById('modal-create').addEventListener('click', createChat);
  document.getElementById('new-chat-name').addEventListener('keydown', function (e) {
    if (e.key === 'Enter') createChat();
  });

  document.getElementById('btn-send').addEventListener('click', sendMessage);
  document.getElementById('message-input').addEventListener('keydown', function (e) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  });

  document.getElementById('modal-new-chat').addEventListener('click', function (e) {
    if (e.target === this) closeNewChatModal();
  });

  loadChats();

  // Синхронизировать профиль в поиске (если ещё не синхронизирован)
  var email = localStorage.getItem('user_email');
  if (email) {
    fetch(getApiUrl('/users/me'), {
      method: 'POST',
      headers: apiHeaders(),
      body: JSON.stringify({ email: email, display_name: (email.split('@')[0] || '').trim() })
    }).catch(function () {});
  }
})();
