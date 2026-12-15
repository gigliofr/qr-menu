function editItem(itemId) {
    const itemDiv = document.getElementById('item-' + itemId);
    const displayDiv = itemDiv.querySelector('.item-display');
    const editDiv = itemDiv.querySelector('.item-edit-form');

    displayDiv.style.display = 'none';
    editDiv.style.display = 'flex';
}

function cancelEdit(itemId) {
    const itemDiv = document.getElementById('item-' + itemId);
    const displayDiv = itemDiv.querySelector('.item-display');
    const editDiv = itemDiv.querySelector('.item-edit-form');

    displayDiv.style.display = 'block';
    editDiv.style.display = 'none';
}

// Riduce la foto nel browser (lato massimo 1600 px) rispettando l'orientamento
// registrato dal telefono. Se il browser non sa leggerla, invia l'originale.
async function shrinkPhoto(file) {
    try {
        const bitmap = await createImageBitmap(file);
        const scale = Math.min(1, 1600 / Math.max(bitmap.width, bitmap.height));
        const canvas = document.createElement('canvas');
        canvas.width = Math.max(1, Math.round(bitmap.width * scale));
        canvas.height = Math.max(1, Math.round(bitmap.height * scale));
        const ctx = canvas.getContext('2d');
        ctx.fillStyle = '#fff';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
        ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
        const blob = await new Promise(resolve => canvas.toBlob(resolve, 'image/jpeg', 0.9));
        return blob || file;
    } catch (err) {
        return file;
    }
}

async function sendPhoto(file, url, button) {
    const originalText = button.innerHTML;
    button.innerHTML = '⏳ Caricamento...';
    button.disabled = true;
    try {
        const photo = await shrinkPhoto(file);
        if (photo.size > 5 * 1024 * 1024) {
            throw new Error('La foto è troppo grande (massimo 5 MB)');
        }
        const formData = new FormData();
        formData.append('image', photo, 'foto.jpg');
        const response = await fetch(url, {
            method: 'POST',
            headers: { 'X-CSRF-Token': qrCsrfToken() },
            body: formData
        });
        if (!response.ok) {
            const detail = response.status < 500 ? (await response.text()).trim() : '';
            throw new Error(detail || 'Errore nel caricamento della foto. Riprova.');
        }
        // Ricarica la pagina per mostrare l'immagine
        location.reload();
    } catch (err) {
        console.error('Errore:', err);
        alert(err.message);
        button.innerHTML = originalText;
        button.disabled = false;
    }
}

function uploadImage(menuId, categoryId, itemId, button) {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = 'image/*';
    input.onchange = function () {
        const file = input.files[0];
        if (file) {
            sendPhoto(file, `/admin/menu/${menuId}/category/${categoryId}/item/${itemId}/upload-image`, button);
        }
    };
    input.click();
}


function copyToClipboard(text) {
    navigator.clipboard.writeText(text).then(function() {
        alert('Link copiato negli appunti!');
    }, function(err) {
        console.error('Errore nella copia: ', err);
        // Fallback per browser più vecchi
        const textArea = document.createElement("textarea");
        textArea.value = text;
        document.body.appendChild(textArea);
        textArea.focus();
        textArea.select();
        try {
            document.execCommand('copy');
            alert('Link copiato negli appunti!');
        } catch (err) {
            alert('Impossibile copiare automaticamente. Copia manualmente: ' + text);
        }
        document.body.removeChild(textArea);
    });
}

// Pulsanti della pagina (data-action con gli ID nei data-*).
qrActions.editItem = function (el) {
    editItem(el.dataset.itemId);
};
qrActions.cancelEdit = function (el) {
    cancelEdit(el.dataset.itemId);
};
qrActions.uploadImage = function (el) {
    uploadImage(el.dataset.menuId, el.dataset.categoryId, el.dataset.itemId, el);
};
qrActions.copyMenuLink = function (el) {
    copyToClipboard(el.dataset.copy);
};
