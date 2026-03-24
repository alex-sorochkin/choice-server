'use strict';

function escapeHtml(str) {
  const div = document.createElement('div');
  div.textContent = str;
  return div.innerHTML;
}

function showError(msg) {
  const el = document.getElementById('error-msg');
  el.textContent = msg;
  el.classList.remove('d-none');
}

async function loadProducts() {
  const res = await fetch(`${API_BASE}/products`);
  if (!res.ok) throw new Error('Ошибка загрузки продуктов');
  return res.json();
}

async function deleteProduct(id) {
  const res = await fetch(`${API_BASE}/products/${id}`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Ошибка удаления продукта');
}

function renderProducts(products) {
  const tbody = document.getElementById('products-body');
  tbody.innerHTML = '';

  if (products.length === 0) {
    tbody.innerHTML = '<tr><td colspan="6" class="text-center text-muted py-4">Нет продуктов</td></tr>';
    return;
  }

  for (const p of products) {
    const tr = document.createElement('tr');
    tr.innerHTML = `
      <td>${p.ID}</td>
      <td>${escapeHtml(p.Code)}</td>
      <td>${escapeHtml(p.Name)}</td>
      <td>${p.Rate}</td>
      <td>${p.IsModerated ? '<span class="badge bg-success">Да</span>' : '<span class="badge bg-secondary">Нет</span>'}</td>
      <td>
        <a href="product-edit.html?id=${p.ID}" class="btn btn-sm btn-outline-primary me-1">Редактировать</a>
        <button class="btn btn-sm btn-outline-danger js-delete" data-id="${p.ID}">Удалить</button>
      </td>
    `;
    tbody.appendChild(tr);
  }

  tbody.querySelectorAll('.js-delete').forEach(btn => {
    btn.addEventListener('click', async () => {
      if (!confirm('Удалить продукт?')) return;
      try {
        await deleteProduct(btn.dataset.id);
        await init();
      } catch (e) {
        showError(e.message);
      }
    });
  });
}

async function init() {
  try {
    const products = await loadProducts();
    renderProducts(products);
  } catch (e) {
    showError(e.message);
  }
}

document.addEventListener('DOMContentLoaded', init);
