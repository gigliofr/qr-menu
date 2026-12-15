// Validazione in tempo reale
const password = document.getElementById('password');
const confirmPassword = document.getElementById('confirm_password');
const passwordMatch = document.getElementById('passwordMatch');
const username = document.getElementById('username');

// Controllo match password
function checkPasswordMatch() {
    const pass = password.value;
    const confirmPass = confirmPassword.value;

    if (confirmPass === '') {
        passwordMatch.textContent = '';
        passwordMatch.className = 'password-match';
        return;
    }

    if (pass === confirmPass) {
        passwordMatch.textContent = '✅ Le password coincidono';
        passwordMatch.className = 'password-match valid';
        confirmPassword.classList.remove('field-invalid');
        confirmPassword.classList.add('field-valid');
    } else {
        passwordMatch.textContent = '❌ Le password non coincidono';
        passwordMatch.className = 'password-match invalid';
        confirmPassword.classList.remove('field-valid');
        confirmPassword.classList.add('field-invalid');
    }
}

password.addEventListener('input', checkPasswordMatch);
confirmPassword.addEventListener('input', checkPasswordMatch);

// Validazione username
username.addEventListener('input', function() {
    const value = this.value;
    if (value.length >= 3 && /^[a-zA-Z0-9]+$/.test(value)) {
        this.classList.remove('field-invalid');
        this.classList.add('field-valid');
    } else if (value.length > 0) {
        this.classList.remove('field-valid');
        this.classList.add('field-invalid');
    } else {
        this.classList.remove('field-valid', 'field-invalid');
    }
});

// Validazione form completa
document.getElementById('registerForm').addEventListener('submit', function(e) {
    const pass = password.value;
    const confirmPass = confirmPassword.value;
    const user = username.value.trim();
    const email = document.getElementById('email').value.trim();
    const restaurantName = document.getElementById('restaurant_name').value.trim();
    const privacyConsent = document.getElementById('privacy_consent').checked;

    let errors = [];

    if (user.length < 3) {
        errors.push('Username deve essere di almeno 3 caratteri');
    }

    if (!/^[a-zA-Z0-9]+$/.test(user)) {
        errors.push('Username può contenere solo lettere e numeri');
    }

    if (!email) {
        errors.push('Email è richiesta');
    }

    if (pass.length < 6) {
        errors.push('Password deve essere di almeno 6 caratteri');
    }

    if (pass !== confirmPass) {
        errors.push('Le password non coincidono');
    }

    if (!restaurantName) {
        errors.push('Nome ristorante è richiesto');
    }

    // ⭐ VALIDAZIONE GDPR
    if (!privacyConsent) {
        errors.push('⚠️ Devi accettare la Privacy Policy per continuare (requisito GDPR)');
    }

    if (errors.length > 0) {
        e.preventDefault();
        alert(errors.join('\n'));
    }
});

// Focus sul primo campo
document.addEventListener('DOMContentLoaded', function() {
    username.focus();
});

// Animazione per errori esistenti
const errorDiv = document.querySelector('.errors');
if (errorDiv) {
    errorDiv.style.animation = 'shake 0.5s ease-in-out';
}

// Keyframe per shake animation
const style = document.createElement('style');
style.textContent = `
    @keyframes shake {
        0%, 100% { transform: translateX(0); }
        25% { transform: translateX(-5px); }
        75% { transform: translateX(5px); }
    }
`;
document.head.appendChild(style);
