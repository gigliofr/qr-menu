let categoryCount = 1;

function addCategory() {
    categoryCount++;
    const container = document.getElementById('categories-container');
    const categoryHtml = `
        <div class="category-section">
            <div class="category-header">
                <h4>Categoria ${categoryCount} <button type="button" class="remove-btn" data-action="removeCategory" style="float: right;">✗ Rimuovi Categoria</button></h4>
            </div>
               <div class="form-group">
                   <label>Nome Categoria:
                       <input type="text" name="category_name[]" placeholder="es: Primi Piatti" required>
                   </label>
               </div>
               <div class="form-group">
                   <label>Descrizione Categoria:
                       <input type="text" name="category_description[]" placeholder="es: I nostri primi piatti della tradizione">
                   </label>
               </div>
            <h5>🍽️ Piatti di questa categoria:</h5>
            <div class="items-container">
                <div class="item-row">
                    <input type="text" placeholder="Nome piatto" name="item_name_${categoryCount}[]">
                    <input type="text" placeholder="Descrizione" name="item_description_${categoryCount}[]">
                    <input type="number" step="0.01" placeholder="Prezzo" name="item_price_${categoryCount}[]">
                    <button type="button" class="remove-btn" data-action="removeItem">✗</button>
                </div>
            </div>
            <button type="button" class="btn btn-secondary" data-action="addItem">➕ Aggiungi Piatto</button>
        </div>
    `;
    container.insertAdjacentHTML('beforeend', categoryHtml);
}

function removeCategory(button) {
    if (confirm('Sicuro di voler rimuovere questa categoria?')) {
        button.closest('.category-section').remove();
    }
}

function addItem(button) {
    const itemsContainer = button.previousElementSibling;
    const categoryIndex = Array.from(document.querySelectorAll('.category-section')).indexOf(button.closest('.category-section')) + 1;
    const itemHtml = `
        <div class="item-row">
            <input type="text" placeholder="Nome piatto" name="item_name_${categoryIndex}[]">
            <input type="text" placeholder="Descrizione" name="item_description_${categoryIndex}[]">
            <input type="number" step="0.01" placeholder="Prezzo" name="item_price_${categoryIndex}[]">
            <button type="button" class="remove-btn" data-action="removeItem">✗</button>
        </div>
    `;
    itemsContainer.insertAdjacentHTML('beforeend', itemHtml);
}

function removeItem(button) {
    button.closest('.item-row').remove();
}

// Validation
document.getElementById('menuForm').addEventListener('submit', function(e) {
    const categories = document.querySelectorAll('input[name="category_name[]"]');
    let hasValidCategory = false;

    categories.forEach(cat => {
        if (cat.value.trim()) {
            hasValidCategory = true;
        }
    });

    if (!hasValidCategory) {
        e.preventDefault();
        alert('Inserisci almeno una categoria con un nome valido.');
        return;
    }
});

// Pulsanti della pagina e di quelli aggiunti dinamicamente (data-action).
qrActions.addCategory = function () {
    addCategory();
};
qrActions.removeCategory = function (el) {
    removeCategory(el);
};
qrActions.addItem = function (el) {
    addItem(el);
};
qrActions.removeItem = function (el) {
    removeItem(el);
};
