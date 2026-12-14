// Funzione per copiare negli appunti
function copyToClipboard(text) {
    navigator.clipboard.writeText(text).then(function() {
        // Mostra notifica di successo
        showNotification('✅ Link copiato negli appunti!', 'success');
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
            showNotification('✅ Link copiato negli appunti!', 'success');
        } catch (err) {
            showNotification('⚠️ Impossibile copiare automaticamente', 'error');
        }
        document.body.removeChild(textArea);
    });
}

// Sistema di notifiche toast
function showNotification(message, type = 'info') {
    const notification = document.createElement('div');
    notification.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        background: ${type === 'success' ? 'var(--success-gradient)' : 'var(--danger-gradient)'};
        color: white;
        padding: 15px 25px;
        border-radius: 15px;
        font-weight: 600;
        box-shadow: var(--shadow-soft);
        z-index: 10000;
        animation: slideInRight 0.3s ease-out;
    `;
    notification.innerHTML = message;

    document.body.appendChild(notification);

    setTimeout(() => {
        notification.style.animation = 'slideOutRight 0.3s ease-in';
        setTimeout(() => {
            document.body.removeChild(notification);
        }, 300);
    }, 3000);
}

// Animazioni CSS aggiuntive
const style = document.createElement('style');
style.textContent = `
    @keyframes slideInRight {
        from {
            transform: translateX(100%);
            opacity: 0;
        }
        to {
            transform: translateX(0);
            opacity: 1;
        }
    }
    @keyframes slideOutRight {
        from {
            transform: translateX(0);
            opacity: 1;
        }
        to {
            transform: translateX(100%);
            opacity: 0;
        }
    }
`;
document.head.appendChild(style);

// Effetti di caricamento
document.addEventListener('DOMContentLoaded', function() {
    // Animazione delle card dei menu
    const animatedMenuCards = document.querySelectorAll('.menu-card');
    animatedMenuCards.forEach((card, index) => {
        card.style.opacity = '0';
        card.style.transform = 'translateY(20px)';
        setTimeout(() => {
            card.style.transition = 'all 0.6s ease-out';
            card.style.opacity = '1';
            card.style.transform = 'translateY(0)';
        }, index * 100);
    });

    // Animazione delle statistiche
    const statCards = document.querySelectorAll('.stat-card');
    statCards.forEach((card, index) => {
        const number = card.querySelector('.stat-number');
        const targetValue = parseInt(number.textContent) || 0;
        let currentValue = 0;
        const increment = targetValue / 30;

        const timer = setInterval(() => {
            currentValue += increment;
            if (currentValue >= targetValue) {
                currentValue = targetValue;
                clearInterval(timer);
            }
            number.textContent = Math.floor(currentValue);
        }, 50);
    });

    const menuCards = Array.from(document.querySelectorAll('.menu-card[data-menu-status]'));
    const menuSearch = document.getElementById('menuSearch');
    const menuStatusFilter = document.getElementById('menuStatusFilter');
    const menuFilterMeta = document.getElementById('menuFilterMeta');
    const csrfToken = qrCsrfToken();

    document.querySelectorAll('form[method="POST"]').forEach((form) => {
        if (!form.querySelector('input[name="csrf_token"]')) {
            const input = document.createElement('input');
            input.type = 'hidden';
            input.name = 'csrf_token';
            input.value = csrfToken;
            form.appendChild(input);
        }
    });

    function normalize(value) {
        return (value || '').toLowerCase().trim();
    }

    function updateMenuFilters() {
        const searchTerm = normalize(menuSearch ? menuSearch.value : '');
        const status = menuStatusFilter ? menuStatusFilter.value : 'all';
        let visibleCount = 0;

        menuCards.forEach(card => {
            const cardStatus = card.getAttribute('data-menu-status');
            const text = normalize(card.getAttribute('data-menu-name') + ' ' + card.getAttribute('data-menu-description'));

            const statusMatch = status === 'all' || cardStatus === status;
            const searchMatch = !searchTerm || text.includes(searchTerm);
            const isVisible = statusMatch && searchMatch;

            card.style.display = isVisible ? '' : 'none';
            if (isVisible) {
                visibleCount++;
            }
        });

        if (menuFilterMeta) {
            menuFilterMeta.textContent = 'Menu visibili: ' + visibleCount + ' / ' + menuCards.length;
        }
    }

    if (menuSearch) {
        menuSearch.addEventListener('input', updateMenuFilters);
    }
    if (menuStatusFilter) {
        menuStatusFilter.addEventListener('change', updateMenuFilters);
    }
    updateMenuFilters();

});

// Pulsante "Copia link" del menu attivo (data-action="copy" data-copy="...").
qrActions.copy = function (el) {
    copyToClipboard(el.dataset.copy);
};
