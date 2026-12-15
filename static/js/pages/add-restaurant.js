// Validazione client-side
document.querySelector('form').addEventListener('submit', function(e) {
    const name = document.getElementById('name').value.trim();

    if (!name) {
        e.preventDefault();
        alert('Il nome del ristorante è obbligatorio');
        return;
    }

    if (name.length < 2) {
        e.preventDefault();
        alert('Il nome del ristorante deve essere almeno 2 caratteri');
        return;
    }
});
