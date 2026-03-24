'use strict';

let productId = null;
let userCommentId = null;

function getProductId() {
  const params = new URLSearchParams(window.location.search);
  const id = parseInt(params.get('id'), 10);
  if (!id) throw new Error('ID продукта не указан в URL');
  return id;
}

function escapeHtml(str) {
  const div = document.createElement('div');
  div.textContent = str;
  return div.innerHTML;
}

function showMsg(sectionId, type, msg) {
  const errorEl = document.getElementById(`${sectionId}-error`);
  const successEl = document.getElementById(`${sectionId}-success`);
  if (type === 'error') {
    if (errorEl) { errorEl.textContent = msg; errorEl.classList.remove('d-none'); }
    if (successEl) successEl.classList.add('d-none');
  } else {
    if (successEl) { successEl.textContent = msg; successEl.classList.remove('d-none'); }
    if (errorEl) errorEl.classList.add('d-none');
  }
}

function hideMsg(sectionId) {
  const errorEl = document.getElementById(`${sectionId}-error`);
  const successEl = document.getElementById(`${sectionId}-success`);
  if (errorEl) errorEl.classList.add('d-none');
  if (successEl) successEl.classList.add('d-none');
}

// --- Продукт ---

async function loadProduct(id) {
  const res = await fetch(`${API_BASE}/products/${id}`);
  if (!res.ok) throw new Error('Продукт не найден');
  return res.json();
}

function populateProductForm(p) {
  document.getElementById('code').value = p.Code ?? '';
  document.getElementById('name').value = p.Name ?? '';
  document.getElementById('rate').value = p.Rate ?? '';
  document.getElementById('product-comment').value = p.Comment ?? '';
  document.getElementById('last_sync_at').value = p.LastSyncAt ?? '';
  document.getElementById('is_moderated').checked = !!p.IsModerated;
}

async function saveProduct(id) {
  const form = document.getElementById('product-form');
  if (!form.checkValidity()) {
    form.classList.add('was-validated');
    return false;
  }

  const code = document.getElementById('code').value.trim();
  const name = document.getElementById('name').value.trim();
  const rate = parseFloat(document.getElementById('rate').value);
  const commentVal = document.getElementById('product-comment').value.trim();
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

  const res = await fetch(`${API_BASE}/products/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

  if (!res.ok) {
    const data = await res.json();
    throw new Error(data.error || 'Ошибка сохранения продукта');
  }

  return true;
}

// --- Фотографии ---

async function loadPhotos(id) {
  const res = await fetch(`${API_BASE}/products/${id}/photos`);
  if (!res.ok) throw new Error('Ошибка загрузки фотографий');
  return res.json();
}

async function deletePhoto(photoId) {
  const res = await fetch(`${API_BASE}/photos/${photoId}`, { method: 'DELETE' });
  if (!res.ok) throw new Error('Ошибка удаления фотографии');
}

async function uploadPhoto(id, file, isMain) {
  const formData = new FormData();
  formData.append('product_id', id);
  formData.append('user_id', USER_ID);
  formData.append('is_main', isMain ? 'true' : 'false');
  formData.append('file', file);

  const res = await fetch(`${API_BASE}/photos`, {
    method: 'POST',
    body: formData,
  });

  if (!res.ok) {
    const data = await res.json();
    throw new Error(data.error || 'Ошибка загрузки фотографии');
  }

  return res.json();
}

function renderPhotos(photos) {
  const list = document.getElementById('photos-list');
  list.innerHTML = '';

  if (!photos || photos.length === 0) {
    list.innerHTML = '<p class="text-muted mb-0">Нет фотографий</p>';
    return;
  }

  for (const photo of photos) {
    const col = document.createElement('div');
    col.className = 'col';

    const imgSrc = photo.FileData
      ? `data:image/*;base64,${photo.FileData}`
      : '';

    col.innerHTML = `
      <div class="card h-100">
        ${imgSrc
          ? `<img src="${imgSrc}" class="card-img-top" alt="${escapeHtml(photo.FileName)}" style="height:160px;object-fit:cover;" />`
          : '<div class="bg-light d-flex align-items-center justify-content-center" style="height:160px;"><span class="text-muted">Нет превью</span></div>'
        }
        <div class="card-body p-2">
          <p class="card-text small text-truncate mb-1" title="${escapeHtml(photo.FileName)}">${escapeHtml(photo.FileName)}</p>
          ${photo.IsMain ? '<span class="badge bg-success mb-2 d-block">Главная</span>' : ''}
          <button class="btn btn-sm btn-outline-danger w-100 js-delete-photo" data-id="${photo.ID}">Удалить</button>
        </div>
      </div>
    `;
    list.appendChild(col);
  }

  list.querySelectorAll('.js-delete-photo').forEach(btn => {
    btn.addEventListener('click', async () => {
      if (!confirm('Удалить фотографию?')) return;
      try {
        await deletePhoto(btn.dataset.id);
        await renderPhotosSection();
        showMsg('photos', 'success', 'Фотография удалена');
      } catch (e) {
        showMsg('photos', 'error', e.message);
      }
    });
  });
}

async function renderPhotosSection() {
  try {
    const photos = await loadPhotos(productId);
    renderPhotos(photos);
  } catch (e) {
    showMsg('photos', 'error', e.message);
  }
}

// --- Комментарий ---

async function loadComments(id) {
  const res = await fetch(`${API_BASE}/products/${id}/comments`);
  if (!res.ok) throw new Error('Ошибка загрузки комментариев');
  return res.json();
}

async function createComment(id, text) {
  const res = await fetch(`${API_BASE}/comments`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: USER_ID, product_id: id, comment: text }),
  });
  if (!res.ok) {
    const data = await res.json();
    throw new Error(data.error || 'Ошибка создания комментария');
  }
  return res.json();
}

async function updateComment(commentId, id, text) {
  const res = await fetch(`${API_BASE}/comments/${commentId}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: USER_ID, product_id: id, comment: text }),
  });
  if (!res.ok) {
    const data = await res.json();
    throw new Error(data.error || 'Ошибка обновления комментария');
  }
  return res.json();
}

async function renderCommentSection() {
  try {
    const comments = await loadComments(productId);
    const myComment = comments.find(c => c.UserID === USER_ID);

    if (myComment) {
      userCommentId = myComment.ID;
      document.getElementById('comment-text').value = myComment.Comment;
      document.getElementById('comment-submit').textContent = 'Обновить комментарий';
    } else {
      userCommentId = null;
      document.getElementById('comment-text').value = '';
      document.getElementById('comment-submit').textContent = 'Добавить комментарий';
    }
  } catch (e) {
    showMsg('comment', 'error', e.message);
  }
}

// --- Инициализация ---

document.addEventListener('DOMContentLoaded', async () => {
  try {
    productId = getProductId();
  } catch (e) {
    const el = document.getElementById('error-global');
    el.textContent = e.message;
    el.classList.remove('d-none');
    return;
  }

  try {
    const product = await loadProduct(productId);
    populateProductForm(product);
  } catch (e) {
    showMsg('product', 'error', e.message);
  }

  await Promise.all([renderPhotosSection(), renderCommentSection()]);

  document.getElementById('product-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    hideMsg('product');
    try {
      const saved = await saveProduct(productId);
      if (saved) showMsg('product', 'success', 'Продукт сохранён');
    } catch (err) {
      showMsg('product', 'error', err.message);
    }
  });

  document.getElementById('photo-upload-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    hideMsg('photos');
    const fileInput = document.getElementById('photo-file');
    if (!fileInput.files.length) {
      fileInput.classList.add('is-invalid');
      return;
    }
    fileInput.classList.remove('is-invalid');

    const isMain = document.getElementById('photo-is-main').checked;
    try {
      await uploadPhoto(productId, fileInput.files[0], isMain);
      fileInput.value = '';
      document.getElementById('photo-is-main').checked = false;
      await renderPhotosSection();
      showMsg('photos', 'success', 'Фотография загружена');
    } catch (err) {
      showMsg('photos', 'error', err.message);
    }
  });

  document.getElementById('comment-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const form = document.getElementById('comment-form');
    if (!form.checkValidity()) {
      form.classList.add('was-validated');
      return;
    }
    const text = document.getElementById('comment-text').value.trim();
    hideMsg('comment');
    try {
      if (userCommentId) {
        await updateComment(userCommentId, productId, text);
      } else {
        const created = await createComment(productId, text);
        userCommentId = created.ID;
        document.getElementById('comment-submit').textContent = 'Обновить комментарий';
      }
      showMsg('comment', 'success', 'Комментарий сохранён');
    } catch (err) {
      showMsg('comment', 'error', err.message);
    }
  });
});
