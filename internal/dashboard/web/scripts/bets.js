// Bets. With all channels: how each strategy has done over every settled bet, and
// the newest bets. With one channel: the newest bets placed there. A section stays
// hidden until it has a bet to show.
const BETS_PAGE = 10, BET_RESULT = { WIN: 'BET_WIN', LOSE: 'BET_LOSE', REFUND: 'BET_REFUND' };
let betsSig = '', betsData = null, betsN = BETS_PAGE;
function renderBets() {
  const d = betsData;
  if (!d) return;
  const all = !state.sel, totals = d.strategies || [];
  const latest = (d.bets || []).filter(b => all || b.streamer.toLowerCase() === state.sel);
  const sig = JSON.stringify([state.sel, totals, latest.length, latest[0]?.t, betsN]);
  $('bets').hidden = !all || !totals.length;
  $('recent').hidden = !latest.length;
  if (sig === betsSig) return;
  betsSig = sig;
  const total = totals.reduce((n, s) => n + s.bets, 0);
  text($('bets-n'), fmt(total) + (total === 1 ? ' bet' : ' bets'));
  const cell = (value, className) => el('td', { className: 'num ' + (className || ''), textContent: value });
  $('bets-rows').replaceChildren(...totals.map(s => {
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
  text($('recent-h'), all ? 'Latest bets' : 'Latest bets on this channel');
  const shown = Math.min(latest.length, betsN), hidden = latest.length - shown;
  $('recent-rows').replaceChildren(...latest.slice(0, shown).map(betRow));
  const more = $('more-bets');
  more.hidden = hidden <= 0;
  if (hidden > 0) more.textContent = 'Show ' + fmt(hidden) + ' more';
}
// One settled bet. The channel's name opens that channel, when the miner still has it.
function betRow(b) {
  const when = new Date(b.t), time = el('time', { className: 'num', textContent: dfTip.format(when) });
  time.dateTime = when.toISOString();
  const words = (value, className) => el('td', { className: 'l ' + (className || ''), textContent: value || '–' });
  const name = b.streamer.toLowerCase(), who = el('button', { type: 'button', className: 'who', textContent: b.streamer });
  who.onclick = () => { if (state.streamers.some(s => s.name === name)) { select(name); $('d-name').scrollIntoView({ block: 'center' }); } };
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
$('more-bets').onclick = () => { betsN = Infinity; renderBets(); };
async function loadBets() {
  try { betsData = await getJSON('api/bets'); renderBets(); } catch { /* the next refresh tries again */ }
}
