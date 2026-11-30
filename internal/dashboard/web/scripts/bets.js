// Bets, for all streamers: how each strategy has done over every settled bet,
// and the newest bets themselves. The section stays hidden until there is a bet to show.
const BETS_PAGE = 10, BET_RESULT = { WIN: 'BET_WIN', LOSE: 'BET_LOSE', REFUND: 'BET_REFUND' };
let betsSig = '', betsData = null, betsN = BETS_PAGE;
function renderBets(d) {
  betsData = d;
  const rows = d.strategies || [], latest = d.bets || [];
  const sig = JSON.stringify([rows, latest.length, latest[0]?.t, betsN]);
  if (sig === betsSig) return;
  betsSig = sig;
  $('bets').hidden = !rows.length;
  const total = rows.reduce((n, s) => n + s.bets, 0);
  text($('bets-n'), fmt(total) + (total === 1 ? ' bet' : ' bets'));
  const cell = (value, className) => el('td', { className: 'num ' + (className || ''), textContent: value });
  $('bets-rows').replaceChildren(...rows.map(s => {
    const decided = s.won + s.lost;
    return el('tr', null,
      el('th', { scope: 'row', textContent: s.strategy || 'Unknown' }),
      cell(fmt(s.bets)),
      cell(fmt(s.won)),
      cell(fmt(s.lost)),
      cell(fmt(s.refunded)),
      cell(decided ? Math.round(100 * s.won / decided) + '%' : '–'),
      cell(fmt(s.staked)),
      cell(signed(s.net), cls(s.net)));
  }));
  const shown = Math.min(latest.length, betsN), hidden = latest.length - shown;
  $('recent-rows').replaceChildren(...latest.slice(0, shown).map(betRow));
  const more = $('more-bets');
  more.hidden = hidden <= 0;
  if (hidden > 0) more.textContent = 'Show ' + fmt(hidden) + ' more';
}
// One settled bet. The streamer's name opens that streamer, when the miner still has them.
function betRow(b) {
  const when = new Date(b.t), time = el('time', { className: 'num', textContent: dfTip.format(when) });
  time.dateTime = when.toISOString();
  const words = (value, className) => el('td', { className: 'l ' + (className || ''), textContent: value || '–' });
  const who = el('button', { type: 'button', className: 'who', textContent: b.streamer });
  who.onclick = () => { if (state.streamers.some(s => s.name === b.streamer)) { select(b.streamer); $('d-name').scrollIntoView({ block: 'center' }); } };
  const result = BET_RESULT[b.result];
  return el('tr', null,
    el('td', null, time),
    el('td', { className: 'l' }, who),
    words(b.title, 'wrap'),
    words(b.outcome, 'wrap'),
    words(b.strategy),
    el('td', { className: 'num', textContent: fmt(b.stake) }),
    el('td', { className: 'l' }, result ? tag(result) : b.result),
    el('td', { className: 'num ' + cls(b.gained), textContent: signed(b.gained) }));
}
$('more-bets').onclick = () => { betsN = Infinity; if (betsData) renderBets(betsData); };
async function loadBets() {
  try { renderBets(await getJSON('api/bets')); } catch { /* the next refresh tries again */ }
}
