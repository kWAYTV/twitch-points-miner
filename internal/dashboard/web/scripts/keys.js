// Keyboard: what the pointer can do on this page, one key each. The list of keys
// opens from the foot of the sidebar, or with "?".
const keysPanel = $('keys'), keysButton = $('keys-b');
const RANGE_KEY = { 1: '24h', 2: '7d', 3: '30d', 4: 'all' };
function showKeys(open) {
  keysPanel.hidden = !open;
  keysButton.setAttribute('aria-expanded', open);
}
keysButton.onclick = () => showKeys(keysPanel.hidden);
document.addEventListener('keydown', e => {
  if (e.ctrlKey || e.metaKey || e.altKey) return;
  if (e.key === 'Escape' && !keysPanel.hidden) { showKeys(false); return; }
  // A key typed into the filter is text.
  if (e.target instanceof HTMLInputElement) return;
  if (e.key === '/') { e.preventDefault(); q.focus(); q.select(); }
  else if (e.key === 'j' || e.key === 'k') step(e.key === 'j' ? 1 : -1);
  else if (e.key === 'a') select(null);
  else if (RANGE_KEY[e.key]) setRange(RANGE_KEY[e.key]);
  else if (e.key === 't') $('theme').click();
  else if (e.key === '?') showKeys(keysPanel.hidden);
});
