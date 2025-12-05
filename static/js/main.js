// Общие функции для всего сайта
document.addEventListener("DOMContentLoaded", function () {
  // Инициализация
  initTheme();
  initMobileMenu();

  // Проверка авторизации
  checkAuth();
});

// Проверка авторизации
async function checkAuth() {
  const token = localStorage.getItem("token");
  if (token) {
    try {
      const response = await fetch("/api/user/profile", {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (response.ok) {
        // Пользователь авторизован
        const userData = await response.json();
        updateUIForLoggedInUser(userData.user);
      } else {
        // Токен недействителен
        localStorage.removeItem("token");
      }
    } catch (error) {
      console.error("Ошибка проверки авторизации:", error);
    }
  }
}

// Обновление UI для авторизованного пользователя
function updateUIForLoggedInUser(user) {
  // Обновляем меню пользователя
  const userMenu = document.querySelector(".user-menu");
  if (userMenu) {
    userMenu.innerHTML = `
            <a href="/profile" class="user-link">
                <i class="fas fa-user-circle"></i>
                ${user.name || user.email}
            </a>
            <button class="btn btn-outline" onclick="logout()">Выйти</button>
        `;
  }
}

// Выход
function logout() {
  localStorage.removeItem("token");
  localStorage.removeItem("cart");
  window.location.href = "/";
}

// Инициализация темы
function initTheme() {
  const theme = localStorage.getItem("theme") || "light";
  document.body.setAttribute("data-theme", theme);
}

// Мобильное меню
function initMobileMenu() {
  const mobileMenuBtn = document.createElement("button");
  mobileMenuBtn.className = "mobile-menu-btn";
  mobileMenuBtn.innerHTML = '<i class="fas fa-bars"></i>';

  const nav = document.querySelector(".nav");
  if (nav && window.innerWidth <= 768) {
    nav.parentNode.insertBefore(mobileMenuBtn, nav);
    mobileMenuBtn.addEventListener("click", () => {
      nav.classList.toggle("mobile-open");
    });
  }
}

// Уведомления
function showNotification(message, type = "info") {
  const notification = document.createElement("div");
  notification.className = `notification notification-${type}`;
  notification.innerHTML = `
        <span>${message}</span>
        <button onclick="this.parentElement.remove()">&times;</button>
    `;

  document.body.appendChild(notification);

  setTimeout(() => {
    if (notification.parentElement) {
      notification.remove();
    }
  }, 3000);
}

// ПОКАЗАТЬ ПОЛЬЗОВАТЕЛЕЙ (реальные данные)
async function showUsers() {
  try {
    notify.info("Загружаем пользователей...", "Загрузка");

    const data = await api.getUsers();

    document.getElementById("table-title").textContent = "Список пользователей";
    document.getElementById("add-new-btn").style.display = "block";
    document.getElementById("add-new-btn").onclick = () =>
      openCreateModal("user");

    renderUsersTable(data.users || []);
    document.getElementById("table-container").style.display = "block";
  } catch (error) {
    notify.error("Не удалось загрузить пользователей", "Ошибка");
    console.error("Error loading users:", error);

    // Показываем примерные данные при ошибке
    renderUsersTable([
      {
        id: 1,
        email: "admin@smeshariki.ru",
        first_name: "Админ",
        last_name: "Админов",
        role: "admin",
        created_at: "2024-01-15",
      },
      {
        id: 2,
        email: "user@example.com",
        first_name: "Иван",
        last_name: "Петров",
        role: "user",
        created_at: "2024-01-20",
      },
    ]);
  }
}

// ОТКРЫТЬ МОДАЛЬНОЕ ОКНО ДЛЯ СОЗДАНИЯ ПОЛЬЗОВАТЕЛЯ
function openCreateUserModal() {
  currentEditId = null;
  currentEditType = "user";

  const modal = document.getElementById("userModal");
  modal.querySelector("h2").innerHTML =
    '<i class="fas fa-user-plus"></i> Создание пользователя';
  modal.querySelector("form").reset();
  modal.style.display = "block";
}

// РЕНДЕРИНГ ТАБЛИЦЫ ПОЛЬЗОВАТЕЛЕЙ
function renderUsersTable(users) {
  let tableHTML = `
        <div style="margin-bottom: 20px;">
            <input type="text" id="userSearch" placeholder="Поиск по email или имени..."
                   style="width: 100%; padding: 10px; border: 2px solid #e0e0e0; border-radius: 5px;">
        </div>
        <div style="overflow-x: auto;">
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Email</th>
                        <th>Имя</th>
                        <th>Роль</th>
                        <th>Дата регистрации</th>
                        <th>Действия</th>
                    </tr>
                </thead>
                <tbody>
    `;

  users.forEach((user) => {
    const fullName =
      `${user.first_name || ""} ${user.last_name || ""}`.trim() || "—";
    const roleBadge =
      user.role === "admin"
        ? '<span style="color: #ff6b6b; font-weight: bold;">Админ</span>'
        : '<span style="color: #4ecdc4;">Пользователь</span>';

    tableHTML += `
            <tr>
                <td>${user.id}</td>
                <td><strong>${user.email}</strong></td>
                <td>${fullName}</td>
                <td>${roleBadge}</td>
                <td>${formatDate(user.created_at)}</td>
                <td>
                    <button class="action-btn btn-edit" onclick="editUser(${user.id})"
                            style="padding: 5px 10px; margin: 2px;" title="Редактировать">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button class="action-btn btn-delete" onclick="deleteUser(${user.id})"
                            style="padding: 5px 10px; margin: 2px;" title="Удалить"
                            ${user.role === "admin" ? "disabled" : ""}>
                        <i class="fas fa-trash"></i>
                    </button>
                </td>
            </tr>
        `;
  });

  tableHTML += `</tbody></table></div>`;
  document.getElementById("data-table").innerHTML = tableHTML;
}

// ФОРМАТИРОВАНИЕ ДАТЫ
function formatDate(dateString) {
  if (!dateString) return "—";
  const date = new Date(dateString);
  return date.toLocaleDateString("ru-RU");
}

// СОЗДАТЬ ПОЛЬЗОВАТЕЛЯ
async function createUser(userData) {
  try {
    notify.info("Создаем пользователя...", "Пожалуйста подождите");

    const response = await api.createUser(userData);

    if (response.success) {
      notify.success("Пользователь успешно создан!", "Успех");
      closeModal("userModal");
      await showUsers(); // Обновляем таблицу
      return true;
    } else {
      notify.error(
        response.error || "Ошибка при создании пользователя",
        "Ошибка",
      );
      return false;
    }
  } catch (error) {
    notify.error(error.message || "Ошибка подключения к серверу", "Ошибка");
    return false;
  }
}

// ОБНОВИТЬ ПОЛЬЗОВАТЕЛЯ
async function updateUser(id, userData) {
  try {
    notify.info("Обновляем пользователя...", "Пожалуйста подождите");

    const response = await api.updateUser(id, userData);

    if (response.success) {
      notify.success("Пользователь успешно обновлен!", "Успех");
      closeModal("userModal");
      await showUsers(); // Обновляем таблицу
      return true;
    } else {
      notify.error(
        response.error || "Ошибка при обновлении пользователя",
        "Ошибка",
      );
      return false;
    }
  } catch (error) {
    notify.error(error.message || "Ошибка подключения к серверу", "Ошибка");
    return false;
  }
}

// УДАЛИТЬ ПОЛЬЗОВАТЕЛЯ
async function deleteUser(id) {
  if (!confirm(`Вы уверены, что хотите удалить пользователя #${id}?`)) {
    return;
  }

  try {
    notify.info("Удаляем пользователя...", "Пожалуйста подождите");

    const response = await api.deleteUser(id);

    if (response.success) {
      notify.success("Пользователь успешно удален!", "Успех");
      await showUsers(); // Обновляем таблицу
    } else {
      notify.error(
        response.error || "Ошибка при удалении пользователя",
        "Ошибка",
      );
    }
  } catch (error) {
    notify.error(error.message || "Ошибка подключения к серверу", "Ошибка");
  }
}

// РЕДАКТИРОВАТЬ ПОЛЬЗОВАТЕЛЯ
async function editUser(id) {
  try {
    notify.info("Загружаем данные пользователя...", "Загрузка");

    const data = await api.getUsers();
    const users = data.users || [];
    const user = users.find((u) => u.id === id);

    if (user) {
      currentEditId = id;
      currentEditType = "user";

      const modal = document.getElementById("userModal");
      modal.querySelector("h2").innerHTML =
        '<i class="fas fa-edit"></i> Редактирование пользователя';

      document.getElementById("userEmail").value = user.email;
      document.getElementById("userFirstName").value = user.first_name || "";
      document.getElementById("userLastName").value = user.last_name || "";
      document.getElementById("userPhone").value = user.phone || "";
      document.getElementById("userRole").value = user.role || "user";

      // Пароль не показываем для редактирования
      document.getElementById("userPassword").placeholder =
        "Оставьте пустым, чтобы не менять";
      document.getElementById("userPassword").required = false;

      modal.style.display = "block";
    } else {
      notify.error("Пользователь не найден", "Ошибка");
    }
  } catch (error) {
    notify.error("Не удалось загрузить данные пользователя", "Ошибка");
    console.error("Error loading user data:", error);
  }
}

// ОБРАБОТЧИК ФОРМЫ ПОЛЬЗОВАТЕЛЯ
document
  .getElementById("userForm")
  .addEventListener("submit", async function (e) {
    e.preventDefault();

    const userData = {
      email: document.getElementById("userEmail").value,
      password: document.getElementById("userPassword").value,
      first_name: document.getElementById("userFirstName").value,
      last_name: document.getElementById("userLastName").value,
      phone: document.getElementById("userPhone").value,
      role: document.getElementById("userRole").value,
    };

    // Валидация
    if (!userData.email) {
      notify.warning("Email обязателен", "Внимание");
      return;
    }

    if (!currentEditId && !userData.password) {
      notify.warning("Пароль обязателен для нового пользователя", "Внимание");
      return;
    }

    if (userData.password && userData.password.length < 6) {
      notify.warning("Пароль должен быть не менее 6 символов", "Внимание");
      return;
    }

    if (currentEditId) {
      // При редактировании удаляем пароль если он не был изменен
      if (!userData.password) {
        delete userData.password;
      }
      await updateUser(currentEditId, userData);
    } else {
      await createUser(userData);
    }
  });
