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

function uploadImage(menuId, categoryId, itemId, button) {
    const csrfToken = qrCsrfToken();
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = 'image/*';
    input.multiple = false;

    input.onchange = function(e) {
        const file = e.target.files[0];
        if (!file) return;

        // Validazione file
        if (!file.type.startsWith('image/')) {
            alert('Per favore seleziona un file immagine valido.');
            return;
        }

        if (file.size > 5 * 1024 * 1024) { // 5MB
            alert('Il file è troppo grande. Massimo 5MB.');
            return;
        }

        // Crea form per upload
        const formData = new FormData();
        formData.append('image', file);
        formData.append('csrf_token', csrfToken);

        const uploadUrl = `/admin/menu/${menuId}/category/${categoryId}/item/${itemId}/upload-image`;

        // Mostra indicatore di caricamento
        const originalText = button.innerHTML;
        button.innerHTML = '⏳ Caricamento...';
        button.disabled = true;

        fetch(uploadUrl, {
            method: 'POST',
            body: formData
        })
        .then(response => {
            if (response.ok) {
                // Ricarica la pagina per mostrare l'immagine
                location.reload();
            } else {
                throw new Error('Errore nel caricamento');
            }
        })
        .catch(error => {
            console.error('Errore:', error);
            alert('Errore nel caricamento dell\'immagine. Riprova.');
            button.innerHTML = originalText;
            button.disabled = false;
        });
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
    copyToClipboard(window.location.origin + '/menu/' + el.dataset.menuId);
};
