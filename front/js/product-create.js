'use strict';

function showError(msg) {
  const el = document.getElementById('error-msg');
  el.textContent = msg;
  el.classList.remove('d-none');
  document.getElementById('success-msg').classList.add('d-none');
}

function showSuccess(msg) {
  const el = document.getElementById('success-msg');
  el.textContent = msg;
  el.classList.remove('d-none');
  document.getElementById('error-msg').classList.add('d-none');
}

document.addEventListener('DOMContentLoaded', () => {
  const form = document.getElementById('create-form');

  form.addEventListener('submit', async (e) => {
    e.preventDefault();

    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      return;
    }

    const code = document.getElementById('code').value.trim();
    const name = document.getElementById('name').value.trim();
    const rate = parseFloat(document.getElementById('rate').value);
    const commentVal = document.getElementById('comment').value.trim();
    const lastSyncAtVal = document.getElementById('last_sync_at').value.trim();
    const isModerated = document.getElementById('is_moderated').checked;

    const body = {
      code,
      name,
      rate,
      is_moderated: isModerated,
      comment: commentVal || null,
      last_sync_at: lastSyncAtVal ? parseInt(lastSyncAtVal, 10) : null,
    };

    try {
      const res = await fetch(`${API_BASE}/products`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      });

      if (!res.ok) {
        const data = await res.json();
        showError(data.error || 'Ошибка создания продукта');
        return;
      }

      const created = await res.json();
      showSuccess(`Продукт #${created.ID} создан. Переходим к списку...`);
      setTimeout(() => { window.location.href = 'index.html'; }, 1200);
    } catch (e) {
      showError('Сетевая ошибка: ' + e.message);
    }
  });
});
