'use strict';
const picker = document.getElementById('theme');
picker.addEventListener('change', () => {
  document.documentElement.dataset.theme = ['ledger','vault','hc'].includes(picker.value) ? picker.value : 'ledger';
});
