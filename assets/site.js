'use strict';
const picker = document.getElementById('theme');
const frame = document.querySelector('[data-drafting] .draft-bg');
function applyTheme() {
  const theme = ['ledger','vault','hc'].includes(picker.value) ? picker.value : 'ledger';
  document.documentElement.dataset.theme = theme;
  if (frame && typeof window.CkDotBg === 'function') {
    frame.innerHTML = window.CkDotBg({w:660,h:166,theme});
  }
}
picker.addEventListener('change',applyTheme);
const forced = window.matchMedia('(forced-colors: active)');
forced.addEventListener('change',applyTheme);
applyTheme();
