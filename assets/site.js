'use strict';
const picker = document.getElementById('theme');
picker.addEventListener('change', () => {
  document.documentElement.dataset.theme = ['ledger','vault','hc'].includes(picker.value) ? picker.value : 'ledger';
});
const lookup = document.getElementById('find');
if (lookup) lookup.addEventListener('submit', event => {
  event.preventDefault();
  const hash = lookup.querySelector('select').value;
  const section = document.getElementById(hash.slice(1));
  if (section) {
    location.hash = hash;
    section.tabIndex = -1;
    section.focus({preventScroll:true});
    section.scrollIntoView();
  }
});
function grids() {
  document.querySelectorAll('.paper').forEach(el => {
    const {width:w,height:h}=el.getBoundingClientRect();
    el.innerHTML=window.CkDotBg({w,h,theme:document.documentElement.dataset.theme});
  });
}
window.addEventListener('resize',grids);
picker.addEventListener('change',grids);
grids();
