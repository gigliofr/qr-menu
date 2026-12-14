// Pulsanti del riquadro preferenze cookie nella cookie policy (handlers/legal.go).
function openCookieSettings() {
    // Funzione che apre il modal delle preferenze cookie
    // Da implementare con il cookie banner
    alert('Pannello preferenze cookie in sviluppo. Attualmente puoi gestire i cookie tramite le impostazioni del browser.');
}

function rejectAllCookies() {
    // Rifiuta tutti i cookie non tecnici
    localStorage.setItem('cookie_consent', JSON.stringify({
        technical: true,  // Sempre true (necessari)
        analytics: false,
        marketing: false,
        timestamp: new Date().toISOString()
    }));
    alert('✅ Preferenze salvate: solo cookie tecnici attivi.');
    location.reload();
}

qrActions.openCookieSettings = function () {
    openCookieSettings();
};
qrActions.rejectAllCookies = function () {
    rejectAllCookies();
};
