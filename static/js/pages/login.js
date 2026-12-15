// Pagina di accesso: il form invia le credenziali al server (POST /login),
// che risponde con l'errore nella pagina. Qui solo il controllo dei campi
// vuoti e il pulsante per l'accesso ospite.
(function () {
  var form = document.getElementById('loginForm');
  var errorDiv = document.getElementById('errorMessage');
  var guestButton = document.getElementById('guestButton');

  form.addEventListener('submit', function (e) {
    var email = document.getElementById('email').value.trim();
    var password = document.getElementById('password').value.trim();
    if (!email || !password) {
      e.preventDefault();
      errorDiv.textContent = 'Email e password sono obbligatori';
      errorDiv.classList.add('show');
      return;
    }
    var submitButton = form.querySelector('button[type="submit"]');
    submitButton.disabled = true;
    submitButton.textContent = 'Accesso in corso...';
  });

  guestButton.addEventListener('click', function () {
    window.location.href = '/templates/guest_access.html';
  });
})();
