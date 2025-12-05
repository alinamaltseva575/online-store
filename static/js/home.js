// Загрузка популярных товаров
document.addEventListener("DOMContentLoaded", function () {
  loadPopularProducts();
  checkCart();

  // Форма загрузки баннера
  const bannerForm = document.getElementById("banner-upload-form");
  if (bannerForm) {
    bannerForm.addEventListener("submit", handleBannerUpload);
  }
});

// Загрузка популярных товаров
async function loadPopularProducts() {
  try {
    const response = await fetch("/api/products");
    const data = await response.json();

    if (data.products && data.products.length > 0) {
      displayProducts(data.products.slice(0, 4)); // Показываем первые 4 товара
    }
  } catch (error) {
    console.error("Ошибка загрузки товаров:", error);
    document.getElementById("popular-products").innerHTML =
      '<p class="error">Не удалось загрузить товары</p>';
  }
}

// Отображение товаров
function displayProducts(products) {
  const container = document.getElementById("popular-products");

  if (products.length === 0) {
    container.innerHTML = "<p>Товаров пока нет</p>";
    return;
  }

  const productsHTML = products
    .map(
      (product) => `
        <div class="product-card">
            <div class="product-image">
                <img src="${product.image || "/static/images/product-placeholder.jpg"}"
                     alt="${product.name}">
            </div>
            <div class="product-info">
                <h4 class="product-name">${product.name}</h4>
                <p class="product-price">${product.price.toFixed(2)} ₽</p>
                <div class="product-actions">
                    <button class="btn btn-outline" onclick="viewProduct('${product.slug}')">
                        Подробнее
                    </button>
                    <button class="btn btn-primary" onclick="addToCart(${product.id})">
                        В корзину
                    </button>
                </div>
            </div>
        </div>
    `,
    )
    .join("");

  container.innerHTML = productsHTML;
}

// Проверка корзины
function checkCart() {
  const cart = JSON.parse(localStorage.getItem("cart") || "[]");
  const cartCount = cart.reduce((sum, item) => sum + item.quantity, 0);

  // Обновляем счетчик в шапке
  document.querySelector(".cart-count").textContent = cartCount;

  // Показываем/скрываем содержимое корзины
  const cartEmpty = document.getElementById("cart-empty");
  const cartItems = document.getElementById("cart-items");

  if (cartCount === 0) {
    cartEmpty.style.display = "block";
    if (cartItems) cartItems.style.display = "none";
  } else {
    cartEmpty.style.display = "none";
    if (cartItems) {
      cartItems.style.display = "block";
      displayCartPreview(cart);
    }
  }
}

// Предпросмотр корзины
function displayCartPreview(cart) {
  const container = document.getElementById("cart-items");
  if (!container) return;

  const itemsHTML = cart
    .slice(0, 3)
    .map(
      (item) => `
        <div class="cart-preview-item">
            <span>${item.name}</span>
            <span>${item.quantity} шт.</span>
        </div>
    `,
    )
    .join("");

  container.innerHTML = itemsHTML;

  if (cart.length > 3) {
    container.innerHTML += `<p>...и еще ${cart.length - 3} товаров</p>`;
  }
}

// Добавление в корзину
function addToCart(productId) {
  // TODO: Реализовать добавление в корзину через API
  alert(`Товар ${productId} добавлен в корзину!`);

  // Обновляем корзину
  const cart = JSON.parse(localStorage.getItem("cart") || "[]");
  cart.push({ id: productId, quantity: 1, name: `Товар ${productId}` });
  localStorage.setItem("cart", JSON.stringify(cart));
  checkCart();
}

// Просмотр товара
function viewProduct(slug) {
  window.location.href = `/product/${slug}`;
}

// Загрузка баннера
async function handleBannerUpload(e) {
  e.preventDefault();

  const fileInput = document.getElementById("banner-file");
  const file = fileInput.files[0];

  if (!file) {
    alert("Выберите файл для загрузки");
    return;
  }

  // TODO: Реализовать загрузку на сервер
  const formData = new FormData();
  formData.append("banner", file);

  try {
    const response = await fetch("/api/admin/upload-banner", {
      method: "POST",
      body: formData,
    });

    if (response.ok) {
      alert("Баннер успешно загружен!");
      // Обновляем изображение на странице
      const bannerImg = document.getElementById("banner-img");
      bannerImg.src = URL.createObjectURL(file);
    } else {
      alert("Ошибка загрузки баннера");
    }
  } catch (error) {
    console.error("Ошибка:", error);
    alert("Ошибка загрузки баннера");
  }
}
