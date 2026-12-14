// Azioni dichiarate nei template con data-action / data-confirm.
// La CSP non ammette gestori inline (onclick, onsubmit...): i pulsanti
// indicano l'azione con data-action e le pagine la registrano in qrActions.
(function () {
  'use strict';

  var actions = window.qrActions = window.qrActions || {};

  // Azioni comuni a tutte le pagine.
  actions.back = function (el, ev) {
    ev.preventDefault();
    history.back();
  };

  // Conferma prima di click su pulsanti o link con data-confirm.
  document.addEventListener('click', function (ev) {
    var c = ev.target.closest('[data-confirm]');
    if (c && !(c instanceof HTMLFormElement) && !window.confirm(c.dataset.confirm)) {
      ev.preventDefault();
      ev.stopImmediatePropagation();
    }
  }, true);

  // Conferma prima dell'invio dei form con data-confirm.
  document.addEventListener('submit', function (ev) {
    var form = ev.target;
    if (form instanceof HTMLFormElement && form.dataset.confirm && !window.confirm(form.dataset.confirm)) {
      ev.preventDefault();
      ev.stopImmediatePropagation();
    }
  }, true);

  document.addEventListener('click', function (ev) {
    var el = ev.target.closest('[data-action]');
    if (!el) return;
    var fn = actions[el.dataset.action];
    if (typeof fn === 'function') fn(el, ev);
  });
})();

// Token CSRF della pagina (renderTemplate lo mette in <meta name="csrf-token">).
function qrCsrfToken() {
  var meta = document.querySelector('meta[name="csrf-token"]');
  return meta ? meta.getAttribute('content') : '';
}
