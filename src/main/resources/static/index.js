const currentUserId = 1001;
let selectedUserId = null;

// Заглушка: список диалогов (ID тех, с кем был контакт)
const dialogUsers = [1002, 1003];

// Заглушка: хранилище сообщений
const testUsers = {
    1002: [],
    1003: []
};

// Отображаем ID текущего пользователя
document.getElementById('currentUserId').textContent = `Ваш ID: ${currentUserId}`;

// Рендерим список диалогов
function renderDialogList() {
    const list = document.getElementById('dialogList');
    list.innerHTML = '';
    dialogUsers.forEach(id => {
        const li = document.createElement('li');
        li.textContent = `ID ${id}`;
        li.style.cursor = 'pointer';
        li.onclick = () => selectUser(id);
        list.appendChild(li);
    });
}

// Выбор собеседника из списка
function selectUser(id) {
    selectedUserId = id;
    updateChatHeader();
    renderMessages();
}

// Обновление шапки чата
function updateChatHeader() {
    document.getElementById('chatHeader').querySelector('.user-info').innerHTML = `
        Ваш ID: ${currentUserId} | Чат с: ${selectedUserId}
        <input type="text" id="searchInput" placeholder="ID собеседника..." />
        <button onclick="searchUser()">Найти</button>
    `;
}

// Поиск собеседника по ID
function searchUser() {
    const input = document.getElementById('searchInput');
    const targetId = parseInt(input.value.trim());
    if (!targetId || isNaN(targetId)) {
        alert('Введите корректный ID');
        return;
    }
    if (!(targetId in testUsers)) {
        testUsers[targetId] = []; // создаём пустой чат для нового ID
    }
    if (!dialogUsers.includes(targetId)) {
        dialogUsers.push(targetId);
        renderDialogList();
    }
    selectUser(targetId);
}

// Отправка сообщения
function sendMessage() {
    const input = document.getElementById('messageInput');
    const text = input.value.trim();
    if (!text || !selectedUserId) return;

    const msg = {
        from: currentUserId,
        to: selectedUserId,
        text: text,
        timestamp: new Date()
    };

    testUsers[selectedUserId].push(msg);
    input.value = '';
    renderMessages();
}

// Рендер сообщений чата
function renderMessages() {
    const msgContainer = document.getElementById('messages');
    msgContainer.innerHTML = '';

    const messages = testUsers[selectedUserId] || [];
    messages.forEach(msg => {
        const div = document.createElement('div');
        div.className = 'message ' + (msg.from === currentUserId ? 'sent' : 'received');
        div.textContent = msg.text;
        msgContainer.appendChild(div);
    });

    // автоскролл вниз
    msgContainer.scrollTop = msgContainer.scrollHeight;
}

// Стартовый рендер диалогов
renderDialogList();
