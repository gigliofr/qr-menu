function copyUrl() {
    const input = document.getElementById('menuUrl');
    input.select();
    input.setSelectionRange(0, 99999);

    navigator.clipboard.writeText(input.value).then(function() {
        const btn = document.querySelector('.copy-btn');
        const originalText = btn.innerHTML;
        btn.innerHTML = '✅ Copiato!';
        btn.style.background = 'linear-gradient(135deg, #28a745 0%, #20c997 100%)';

        setTimeout(() => {
            btn.innerHTML = originalText;
            btn.style.background = 'linear-gradient(135deg, #28a745 0%, #20c997 100%)';
        }, 2000);
    }).catch(function() {
        alert('Link copiato: ' + input.value);
    });
}

function shareNative(button) {
    if (navigator.share) {
        navigator.share({
            title: button.dataset.shareTitle,
            text: 'Scopri il nostro menu digitale!',
            url: button.dataset.shareUrl
        }).catch(console.error);
    } else {
        copyUrl();
    }
}

// Effetti di animazione
document.addEventListener('DOMContentLoaded', function() {
    const buttons = document.querySelectorAll('.share-btn');
    buttons.forEach((btn, index) => {
        btn.style.animationDelay = `${index * 0.1}s`;
        btn.style.animation = 'fadeInUp 0.6s ease-out forwards';
    });
});

// CSS per animazione
const style = document.createElement('style');
style.textContent = `
    @keyframes fadeInUp {
        from {
            opacity: 0;
            transform: translateY(30px);
        }
        to {
            opacity: 1;
            transform: translateY(0);
        }
    }
    .share-btn { opacity: 0; }
`;
document.head.appendChild(style);

// Pulsanti della pagina (data-action).
qrActions.shareNative = function (el, ev) {
    ev.preventDefault();
    shareNative(el);
};
qrActions.copyUrl = function () {
    copyUrl();
};
