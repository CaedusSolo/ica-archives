const $ = (id) => document.getElementById(id);
const api = () => window.go?.main?.DesktopApp;
const state = { page: 'overview', destinationID: '', destinationTab: 'challenges', snapshot: null, challenges: [], history: [], selected: '', challengeLimit: 100, historyLimit: 50, queryVersion: 0, historyVersion: 0, refreshing: false };
const number = (value) => Number(value || 0).toLocaleString();
const percent = (value) => `${Number(value || 0).toFixed(1)}%`;
const date = (value) => new Date(value).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
function node(tag, className, text) { const element = document.createElement(tag); if (className) element.className = className; if (text !== undefined) element.textContent = text; return element; }
function notice(id, text) { $(id).textContent = text || ''; $(id).hidden = !text; }
function empty(parent, text) { parent.replaceChildren(node('div', 'empty', text)); }
function options(id, items, placeholder) {
  const select = $(id), previous = select.value;
  select.replaceChildren(new Option(placeholder, ''), ...items.map(([value, label]) => new Option(label, value)));
  if ([...select.options].some(option => option.value === previous)) select.value = previous;
}
function populateFilters() {
  const snapshot = state.snapshot;
  const destinations = snapshot.Destinations.filter(d => !d.Global && d.ID).map(d => [d.ID, d.Name]);
  options('destination', [...destinations, ['@global', 'Global challenges']], 'All destinations');
  options('history-destination', destinations, 'All destinations');
  options('category', snapshot.Categories.map(value => [value, value]), 'All categories');
  options('mode', snapshot.Modes.map(value => [value, value]), 'All applicable modes');
  populateMissions();
}
function populateMissions() {
  const destination = $('destination').value;
  const missions = state.snapshot.Missions.filter(m => !destination || destination === '@global' || m.DestinationIDs.includes(destination));
  const counts = new Map();
  missions.forEach(m => counts.set(m.Name, (counts.get(m.Name) || 0) + 1));
  options('mission', missions.map(m => [m.ID, counts.get(m.Name) > 1 ? `${m.Name} · ${m.ID.slice(0, 8)}` : m.Name]), 'All applicable missions');
}
function showPage(page) {
  state.page = page;
  const destinationView = page === 'challenges' && !!state.destinationID;
  document.body.classList.toggle('destination-view', destinationView);
  document.querySelector('.page-header').hidden = destinationView;
  $('destination-header').hidden = !destinationView;
  $('destination-filter-label').hidden = destinationView;
  if (destinationView) {
    renderDestination();
    showDestinationTab(state.destinationTab);
  } else {
    for (const name of ['overview', 'mastery', 'unlocks']) $(`destination-${name}`).hidden = true;
    $('challenge-content').hidden = false;
    $('challenge-content').removeAttribute('role');
    $('challenge-content').removeAttribute('aria-labelledby');
  }
  const labels = {
    overview: ['Progress Overview', 'Your progress across the World of Assassination.'],
    destinations: ['Destinations', 'Explore progress and details for each location.'],
    challenges: ['Challenge archive', 'Find your next objective. Explore what remains.'],
    history: ['Completion history', 'A record of the challenges you have completed while monitoring.'],
  };
  $('page-title').textContent = labels[page][0]; $('page-subtitle').textContent = labels[page][1];
  for (const name of Object.keys(labels)) $(`${name}-page`).hidden = name !== page;
  document.querySelectorAll('[data-page]').forEach(button => {
    const active = button.dataset.page === (destinationView ? 'overview' : page);
    button.classList.toggle('active', active);
    if (active) button.setAttribute('aria-current', 'page'); else button.removeAttribute('aria-current');
  });
  $('destinations-menu-toggle').classList.toggle('active', page === 'destinations' || destinationView);
  const destinationsButton = $('destinations-menu-toggle');
  destinationsButton.classList.toggle('active', page === 'destinations' || destinationView);
  if (!state.snapshot) return;
  if (page === 'challenges') queryChallenges();
  if (page === 'history') queryHistory();
}
function progressBar(value, maximum, label) {
  const progress = node('progress', 'destination-progress');
  progress.max = maximum > 0 ? maximum : 1;
  progress.value = Math.max(0, Math.min(value || 0, progress.max));
  progress.setAttribute('aria-label', label);
  return progress;
}
function destinationFullName(destination) {
  const title = destination.DisplayTitle || destination.Name.split(',')[0].trim();
  return destination.Country && !title.toLowerCase().endsWith(destination.Country.toLowerCase()) ? `${title}, ${destination.Country}` : title;
}
function openDestination(destination) {
  state.destinationID = destination.Global ? '' : destination.ID;
  renderDestinationMenu();
  state.destinationTab = 'overview'; state.selected = '';
  $('filters').reset(); $('destination').value = destination.Global ? '@global' : destination.ID;
  populateMissions(); setFiltersExpanded(destination.Global);
  showPage('challenges'); window.scrollTo(0, 0);
}
function renderDestinationMenu() {
  const destinations = state.snapshot.Destinations.filter(d => !d.Global && d.ID);
  const sniperAssassin = new Set(['LOCATION_PARENT_AUSTRIA','LOCATION_PARENT_SALTY','LOCATION_PARENT_CAGED']);
  const hitman2 = new Set(['LOCATION_PARENT_NEWZEALAND','LOCATION_PARENT_MIAMI','LOCATION_PARENT_COLOMBIA','LOCATION_PARENT_MUMBAI','LOCATION_PARENT_NORTHAMERICA','LOCATION_PARENT_ROCKY','LOCATION_PARENT_NORTHSEA','LOCATION_PARENT_GREEDY','LOCATION_PARENT_OPULENT']);
  const hitman3 = new Set(['LOCATION_PARENT_EDGY','LOCATION_PARENT_WET','LOCATION_PARENT_ELEGANT','LOCATION_PARENT_TRAPPED','LOCATION_PARENT_GOLDEN','LOCATION_PARENT_ANCESTRAL']);
  const groups = new Map();
  for (const destination of destinations) {
    const group = destination.ID === 'LOCATION_PARENT_ICA_FACILITY' ? 'Prologue' : destination.ID === 'LOCATION_PARENT_SNUG' ? 'Secret Location' : sniperAssassin.has(destination.ID) ? 'Sniper Assassin' : hitman2.has(destination.ID) ? 'HITMAN 2' : hitman3.has(destination.ID) ? 'HITMAN 3' : 'HITMAN';
    if (!groups.has(group)) groups.set(group, []);
    groups.get(group).push(destination);
  }
  const hitman2Entries = groups.get('HITMAN 2');
  if (hitman2Entries) {
    const ambroseIndex = hitman2Entries.findIndex(d => d.ID === 'LOCATION_PARENT_ROCKY');
    const sgailIndex = hitman2Entries.findIndex(d => d.ID === 'LOCATION_PARENT_NORTHSEA');
    if (ambroseIndex >= 0 && sgailIndex >= 0 && ambroseIndex > sgailIndex) {
      hitman2Entries.splice(sgailIndex, 0, hitman2Entries.splice(ambroseIndex, 1)[0]);
    }
  }
  const items = [];
  const groupOrder = ['Prologue', 'HITMAN', 'HITMAN 2', 'HITMAN 3', 'Sniper Assassin', 'Secret Location'];
  for (const group of groupOrder) {
    const entries = groups.get(group);
    if (!entries?.length) continue;
    items.push(node('div', 'destination-group-label', group));
    for (const destination of entries) {
      const item = node('button', 'destination-subitem'); item.type = 'button';
      const match = (destination.Mastery || '').match(/(\d+)\/(\d+)/);
      const level = match ? Number(match[1]) : 0, maximum = match ? Number(match[2]) : 20;
      const ratio = Math.max(0, Math.min(100, level / (maximum || 20) * 100));
      const ring = node('span', `destination-mastery-ring${level === 20 ? ' complete' : ''}`);
      ring.style.setProperty('--mastery-angle', `${ratio * 3.6}deg`);
      const destinationLabel = destination.DisplayTitle || destination.Name.split(',')[0].trim();
      item.append(ring, node('span', 'destination-subitem-name', destinationLabel), node('span', 'destination-subitem-level', match ? `${match[1]}/${match[2]}` : '—'));
      item.classList.toggle('active', state.destinationID === destination.ID);
      if (state.destinationID === destination.ID) item.setAttribute('aria-current', 'page');
      item.addEventListener('click', () => openDestination(destination));
      items.push(item);
    }
  }
  $('destination-submenu').replaceChildren(...items);
}
function renderDestination() {
  const destination = state.snapshot?.Destinations.find(item => item.ID === state.destinationID && !item.Global);
  if (!destination) return;
  const title = destinationFullName(destination);
  $('destination-breadcrumb-name').textContent = title;
  $('destination-title').textContent = title;
  $('destination-mission').textContent = destination.Mission || '';
  $('destination-mission').hidden = !destination.Mission;
  const description = destination.Description || '';
  const intro = $('destination-intro');
  const introLimit = 150;
  intro.dataset.fullText = description;
  intro.dataset.previewText = description.length > introLimit ? `${description.slice(0, introLimit).trimEnd()}…` : description;
  intro.textContent = intro.dataset.previewText;
  $('destination-intro').hidden = !description;
  $('destination-intro-toggle').hidden = description.length <= introLimit;
  $('destination-intro-toggle').textContent = 'Read more';
  $('destination-intro-toggle').setAttribute('aria-expanded', 'false');
  $('destination-description').textContent = description || 'No in-game description is available in your local catalog.';
  $('destination-overview-heading').textContent = destination.DescriptionSource || 'Location overview';
  const artwork = {
    LOCATION_PARENT_PARIS: 'assets/paris.jpeg',
    LOCATION_PARENT_COASTALTOWN: 'assets/sapienza.jpg',
    LOCATION_PARENT_MARRAKECH: 'assets/marrakesh.webp',
    LOCATION_PARENT_HOKKAIDO: 'assets/hokkaido.webp',
    LOCATION_PARENT_NEWZEALAND: 'assets/hawkes-bay.webp',
    LOCATION_PARENT_MIAMI: 'assets/miami.webp',
    LOCATION_PARENT_COLOMBIA: 'assets/santa-fortuna.webp',
    LOCATION_PARENT_MUMBAI: 'assets/mumbai.webp',
    LOCATION_PARENT_NORTHAMERICA: 'assets/whittleton-creek.webp',
    LOCATION_PARENT_NORTHSEA: 'assets/isle-of-sgail.webp',
    LOCATION_PARENT_GREEDY: 'assets/new-york.webp',
    LOCATION_PARENT_OPULENT: 'assets/haven-island.webp',
    LOCATION_PARENT_ROCKY: 'assets/ambrose-island.webp',
    LOCATION_PARENT_BANGKOK: 'assets/bangkok.jpg',
    LOCATION_PARENT_EDGY: 'assets/berlin.jpg',
    LOCATION_PARENT_TRAPPED: 'assets/carpathian-mountains.jpg',
    LOCATION_PARENT_WET: 'assets/chongqing.webp',
    LOCATION_PARENT_COLORADO: 'assets/colorado.webp',
    LOCATION_PARENT_ANCESTRAL: 'assets/dartmoor.jpg',
    LOCATION_PARENT_GOLDEN: 'assets/dubai.webp',
    LOCATION_PARENT_ELEGANT: 'assets/mendoza.webp',
    LOCATION_PARENT_AUSTRIA: 'assets/himmelstein.webp',
    LOCATION_PARENT_SALTY: 'assets/hantu-port.webp',
    LOCATION_PARENT_CAGED: 'assets/siberia.webp',
    LOCATION_PARENT_ICA_FACILITY: 'assets/ica-facility.webp',
  };
  const art = $('destination-art'), source = artwork[destination.ID];
  if (source) {
    if (art.getAttribute('src') !== source) art.src = source;
    art.classList.toggle('ica-facility-art', destination.ID === 'LOCATION_PARENT_ICA_FACILITY');
    art.classList.toggle('sgail-art', destination.ID === 'LOCATION_PARENT_GOLDEN');
    art.hidden = false;
  }
  else { art.hidden = true; art.removeAttribute('src'); art.classList.remove('ica-facility-art', 'sgail-art'); }
  const tracks = destination.MasteryTracks || [];
  const single = tracks.length === 1 ? tracks[0] : null;
  $('destination-mastery-value').textContent = single?.Known ? `${String(single.Level).padStart(2, '0')} / ${single.MaxLevel}` : tracks.length > 1 ? `${tracks.length} tracks` : 'Unknown';
  $('destination-mastery-progress').replaceChildren(single?.Known ? progressBar(single.Level, single.MaxLevel, 'Mastery level') : node('p', '', tracks.length > 1 ? 'Individual rifle mastery' : 'Mastery unavailable'));
  $('destination-mastery-note').textContent = single?.Known ? `${number(Math.max(0, single.MaxLevel - single.Level))} mastery levels remaining` : tracks.length > 1 ? 'Sniper rifle mastery tracks' : 'Mastery unavailable';
  $('destination-challenges-value').textContent = percent(destination.Totals.CompletionPercent);
  $('destination-challenges-progress').replaceChildren(progressBar(destination.Totals.Completed, destination.Totals.Total, 'Challenge completion'));
  $('destination-challenges-note').textContent = `${number(destination.Totals.Completed)} completed · ${number(destination.Totals.Outstanding)} outstanding`;
  $('destination-category-list').replaceChildren(...(destination.Categories || []).map(category => {
    const row = node('div', 'category-progress-row');
    row.append(node('span', 'category-progress-name', category.Category));
    const track = node('span', 'stat-track');
    const fill = node('span', 'stat-track-fill'); fill.style.width = `${Math.max(0, Math.min(100, category.Totals.CompletionPercent))}%`;
    track.append(fill);
    row.append(track, node('span', 'category-progress-percent', percent(category.Totals.CompletionPercent)));
    return row;
  }));
  $('destination-mastery-tracks').replaceChildren(...tracks.map(track => {
    const item = node('article', 'mastery-track');
    item.append(node('h3', '', track.Label), node('strong', '', track.Known ? `${track.Level} / ${track.MaxLevel}` : `Unknown / ${track.MaxLevel}`));
    if (track.Known) item.append(progressBar(track.Level, track.MaxLevel, `${track.Label} level`), node('p', 'muted', `${number(track.XP)} XP recorded`));
    return item;
  }));
  if (!tracks.length) empty($('destination-mastery-tracks'), 'Mastery data is unavailable for this destination.');
}
function showDestinationTab(name) {
  state.destinationTab = name;
  for (const tab of document.querySelectorAll('[data-destination-tab]')) {
    const active = tab.dataset.destinationTab === name;
    tab.setAttribute('aria-selected', String(active)); tab.tabIndex = active ? 0 : -1;
    $(tab.getAttribute('aria-controls')).hidden = !active;
  }
  $('challenge-content').setAttribute('role', 'tabpanel');
  $('challenge-content').setAttribute('aria-labelledby', 'tab-challenges');
}
function setFiltersExpanded(expanded) {
  $('filter-options').hidden = !expanded;
  $('toggle-filters').setAttribute('aria-expanded', String(expanded));
}
function renderFilterChips() {
  const status = $('status').selectedOptions[0].textContent;
  const chips = [node('span', 'filter-chip status-chip', `${status} · ${number(state.challenges.length)}`)];
  for (const id of ['category', 'mission', 'mode']) {
    if ($(id).value || id === 'category') chips.push(node('span', 'filter-chip', $(id).selectedOptions[0].textContent));
  }
  $('filter-chips').replaceChildren(...chips);
}
function renderOverview() {
  const snapshot = state.snapshot, totals = snapshot.Totals;
  renderDestinationMenu();
  $('stat-completed').textContent = number(totals.Completed);
  $('stat-total').textContent = `of ${number(totals.Total)} unique challenges`;
  $('stat-outstanding').textContent = `${number(totals.Outstanding)} outstanding`;
  $('stat-percent').textContent = percent(totals.CompletionPercent);
  const destinations = snapshot.Destinations.filter(d => !d.Global);
  const mastered = destinations.filter(d => (d.MasteryTracks || []).some(track => track.Known && track.Level === 20)).length;
  $('stat-mastered').textContent = number(mastered);
  $('stat-destination-total').textContent = `of ${number(destinations.length)} destinations`;
  $('destination-count').textContent = `${destinations.length} destinations`;
  $('dest-stat-completed').textContent = number(totals.Completed);
  $('dest-stat-total').textContent = `of ${number(totals.Total)} unique challenges`;
  $('dest-stat-outstanding').textContent = number(totals.Outstanding);
  $('dest-stat-percent').textContent = percent(totals.CompletionPercent);
  const recent = snapshot.RecentlyPlayed;
  const recentCard = $('recent-destination'); recentCard.replaceChildren();
  if (recent && destinations.some(d => d.ID === recent.DestinationID)) {
    const destination = destinations.find(d => d.ID === recent.DestinationID);
    const image = node('img', 'recent-play-art'); image.src = destinationArtwork(recent.DestinationID); image.alt = '';
    const copy = node('div', 'recent-play-copy');
    copy.append(node('h3', '', recent.Mission), node('p', '', recent.DestinationName), node('p', 'muted', date(recent.PlayedAt)));
    const action = node('button', 'recent-play-card'); action.type = 'button'; action.append(image, copy); action.addEventListener('click', () => openDestination(destination));
    recentCard.append(action);
  } else recentCard.append(node('p', '', 'No recent destination activity has been recorded yet.'));
  const mastery = destinations.map(destination => {
    const row = node('button', 'mastery-summary-row'); row.type = 'button';
    const tracks = (destination.MasteryTracks || []).filter(track => track.MaxLevel > 0);
    const ratio = tracks.length ? tracks.reduce((sum, track) => sum + Math.max(0, Math.min(track.Level, track.MaxLevel)) / track.MaxLevel, 0) / tracks.length : 0;
    const mastered = tracks.length > 0 && tracks.every(track => track.Known && track.Level === 20);
    const details = node('span', 'mastery-summary-details');
    details.append(node('span', 'mastery-summary-name', destination.Name), node('span', 'mastery-summary-value', destination.Mastery || 'Unknown'));
    const track = node('span', 'mastery-track-line');
    const fill = node('span', `mastery-track-fill${mastered ? ' complete' : ''}`);
    fill.style.width = `${ratio * 100}%`; track.append(fill);
    row.append(details, track); row.addEventListener('click', () => openDestination(destination)); return row;
  });
  $('mastery-summary').replaceChildren(...mastery);
  const cards = snapshot.Destinations.map((destination, index) => {
    const card = node('button', 'destination-card');
    const body = node('div', 'destination-body');
    body.append(node('span', 'card-label', destination.Global ? 'Across the world' : `Destination ${String(index + 1).padStart(2, '0')}`), node('h3', '', destination.Name));
    const summary = node('div', 'destination-summary');
    summary.append(node('span', '', `${number(destination.Totals.Outstanding)} outstanding`));
    if (destination.Mastery) summary.append(node('span', 'mastery', `Mastery ${destination.Mastery}`));
    body.append(summary, node('span', 'card-action', 'Explore challenges →'));
    const progress = node('div', 'card-progress');
    const count = node('div', 'card-count'); count.append(node('strong', '', `${number(destination.Totals.Completed)} / ${number(destination.Totals.Total)}`), node('span', '', percent(destination.Totals.CompletionPercent)));
    const track = node('div', 'progress-track'), fill = node('div', 'progress-fill'); fill.style.width = `${Math.max(0, Math.min(100, destination.Totals.CompletionPercent))}%`; track.append(fill);
    progress.append(count, track); card.append(body, progress);
    card.addEventListener('click', () => openDestination(destination));
    return card;
  });
  $('destinations').replaceChildren(...cards);
  if (!cards.length) empty($('destinations'), 'No destinations found in this catalog.');
}
function destinationArtwork(id) {
  return ({LOCATION_PARENT_PARIS:'assets/paris.jpeg',LOCATION_PARENT_COASTALTOWN:'assets/sapienza.jpg',LOCATION_PARENT_MARRAKECH:'assets/marrakesh.webp',LOCATION_PARENT_HOKKAIDO:'assets/hokkaido.webp',LOCATION_PARENT_NEWZEALAND:'assets/hawkes-bay.webp',LOCATION_PARENT_MIAMI:'assets/miami.webp',LOCATION_PARENT_COLOMBIA:'assets/santa-fortuna.webp',LOCATION_PARENT_MUMBAI:'assets/mumbai.webp',LOCATION_PARENT_NORTHAMERICA:'assets/whittleton-creek.webp',LOCATION_PARENT_NORTHSEA:'assets/isle-of-sgail.webp',LOCATION_PARENT_GREEDY:'assets/new-york.webp',LOCATION_PARENT_OPULENT:'assets/haven-island.webp',LOCATION_PARENT_ROCKY:'assets/ambrose-island.webp',LOCATION_PARENT_BANGKOK:'assets/bangkok.jpg',LOCATION_PARENT_EDGY:'assets/berlin.jpg',LOCATION_PARENT_TRAPPED:'assets/carpathian-mountains.jpg',LOCATION_PARENT_WET:'assets/chongqing.webp',LOCATION_PARENT_COLORADO:'assets/colorado.webp',LOCATION_PARENT_ANCESTRAL:'assets/dartmoor.jpg',LOCATION_PARENT_GOLDEN:'assets/dubai.webp',LOCATION_PARENT_ELEGANT:'assets/mendoza.webp',LOCATION_PARENT_AUSTRIA:'assets/himmelstein.webp',LOCATION_PARENT_SALTY:'assets/hantu-port.webp',LOCATION_PARENT_CAGED:'assets/siberia.webp',LOCATION_PARENT_ICA_FACILITY:'assets/ica-facility.webp'})[id] || '';
}
function currentFilters() { return { DestinationID: $('destination').value === '@global' ? '' : $('destination').value, GlobalOnly: $('destination').value === '@global', MissionID: $('mission').value, Search: $('search').value.trim(), Category: $('category').value, Mode: $('mode').value }; }
async function queryChallenges() {
  if (!state.snapshot) return;
  const version = ++state.queryVersion;
  $('result-count').textContent = 'Finding challenges…';
  try {
    const report = await api().GetChallenges(currentFilters(), $('status').value);
    if (version !== state.queryVersion) return;
    state.challenges = report.Challenges; state.challengeLimit = 100;
    $('result-count').textContent = `${number(report.Challenges.length)} shown · ${number(report.Totals.Completed)} / ${number(report.Totals.Total)} matching challenges complete`;
    renderFilterChips(); renderChallenges();
  } catch (error) { if (version === state.queryVersion) { $('result-count').textContent = 'Could not load challenges'; $('filter-chips').replaceChildren(); empty($('challenge-list'), String(error)); } }
}
function renderChallenges() {
  const list = $('challenge-list'); list.replaceChildren(); let previousGroup = '';
  for (const challenge of state.challenges.slice(0, state.challengeLimit)) {
    const group = state.destinationID ? challenge.Mission : `${challenge.Destination || 'Unassigned'} / ${challenge.Mission}`;
    if (group !== previousGroup) { list.append(node('h3', 'group-title', group)); previousGroup = group; }
    const row = node('button', 'challenge-row'); row.classList.toggle('selected', state.selected === challenge.ID);
    row.dataset.challengeId = challenge.ID;
    row.setAttribute('aria-pressed', String(state.selected === challenge.ID));
    const body = node('span'); body.append(node('span', 'row-title', challenge.Name), node('span', 'row-meta', `${challenge.Category} · ${challenge.Completed ? 'Completed' : 'Outstanding'}`));
    const chevron = node('span', 'row-chevron', '›'); chevron.setAttribute('aria-hidden', 'true');
    row.append(node('span', 'status-icon', challenge.Completed ? '✓' : '○'), body, chevron);
    row.addEventListener('click', () => {
      state.selected = challenge.ID; renderChallenges();
      if (!$('detail').open) $('detail').showModal();
    }); list.append(row);
  }
  if (!state.challenges.length) empty(list, 'No challenges match these filters. Try another search or reset the filters.');
  $('more-challenges').hidden = state.challengeLimit >= state.challenges.length;
  renderDetail(state.challenges.find(challenge => challenge.ID === state.selected));
}
function renderDetail(challenge) {
  const panel = $('detail'); panel.replaceChildren();
  panel.classList.toggle('has-selection', !!challenge);
  if (!challenge) { if (panel.open) panel.close(); return; }
  const close = node('button', 'detail-close', '×'); close.setAttribute('aria-label', 'Close challenge details');
  close.addEventListener('click', () => panel.close()); panel.append(close);
  panel.append(node('div', 'detail-status', challenge.Completed ? '✓ Completed' : '○ Outstanding'), node('h2', '', challenge.Name), node('p', 'description', challenge.Description));
  const details = node('dl');
  const fields = [['Applicable missions', challenge.Mission], ['Location', challenge.Destination || 'Unassigned'], ['Category', challenge.Category], ['Applicable modes', (challenge.Modes || []).join(', ') || 'Unknown']];
  if (!(challenge.Modes || []).includes('Sniper Assassin')) fields.push(['Mastery XP reward', number(challenge.MasteryXP)]);
  for (const [label, value] of fields) details.append(node('dt', '', label), node('dd', label === 'Applicable missions' ? 'mission' : '', value));
  panel.append(details, node('p', 'challenge-id', `ID · ${challenge.ID}`));
}
async function queryHistory() {
  if (!state.snapshot) return;
  const version = ++state.historyVersion;
  try { const entries = await api().GetHistory($('history-destination').value); if (version !== state.historyVersion) return; state.history = entries; state.historyLimit = 50; renderHistory(); }
  catch (error) { if (version === state.historyVersion) empty($('history-list'), String(error)); }
}
function renderHistory() {
  const records = state.history.slice(0, state.historyLimit).map(entry => {
    const article = node('article', 'history-record'), body = node('div');
    body.append(node('h3', '', entry.Name), node('p', 'history-meta', entry.Known ? `${entry.Location} · ${entry.Category}` : 'Challenge metadata unavailable'));
    if (entry.Description) body.append(node('p', '', entry.Description));
    const observed = node('time', '', `Observed ${date(entry.observedAt)}`); observed.dateTime = entry.observedAt;
    article.append(observed, body); return article;
  });
  $('history-list').replaceChildren(...records);
  if (!records.length) empty($('history-list'), 'No recorded completions for this view. Keep ICA Archives open while playing to build your history.');
  $('more-history').hidden = state.historyLimit >= state.history.length;
}
async function refresh() {
  if (state.refreshing) return;
  state.refreshing = true; $('refresh').disabled = true;
  try {
    if (!api()) throw new Error('Open ICA Archives through the Wails desktop app to connect to your profile.');
    const snapshot = await api().Refresh();
    const changed = snapshot.Revision !== state.snapshot?.Revision;
    state.snapshot = snapshot; $('workspace').hidden = false; $('choose-localization').hidden = true; notice('error', ''); notice('warning', snapshot.Warning);
    $('connection-label').textContent = snapshot.TestMode ? 'Test profile connected' : 'Profile connected'; $('connection-dot').classList.add('online');
    $('profile-label').textContent = `${snapshot.TestMode ? 'Test player' : 'Player'} ${snapshot.ProfileID.slice(0, 8)}`;
    $('last-checked').textContent = `Last checked ${new Date(snapshot.CheckedAt).toLocaleTimeString()}`;
    if (changed) { populateFilters(); renderOverview(); if (state.destinationID) renderDestination(); if (state.page === 'challenges') await queryChallenges(); if (state.page === 'history') await queryHistory(); }
  } catch (error) {
    notice('error', String(error)); $('connection-label').textContent = 'Connection needs attention'; $('connection-dot').classList.remove('online');
    $('choose-localization').hidden = !!state.snapshot || !api();
    if (state.snapshot) $('last-checked').textContent = 'Showing the last successful profile read';
  } finally { $('loading').hidden = true; $('refresh').disabled = false; state.refreshing = false; }
}
document.querySelectorAll('[data-page]').forEach(button => button.addEventListener('click', () => {
  const wasDestination = !!state.destinationID;
  state.destinationID = '';
  if (state.snapshot) renderDestinationMenu();
  if (button.dataset.page === 'challenges' && wasDestination) {
    $('filters').reset(); state.selected = ''; populateMissions(); setFiltersExpanded(true);
  }
  showPage(button.dataset.page); window.scrollTo(0, 0);
}));
$('back-destinations').addEventListener('click', () => { state.destinationID = ''; showPage('overview'); window.scrollTo(0, 0); });
$('destination-art').addEventListener('error', () => { $('destination-art').hidden = true; });
$('toggle-filters').addEventListener('click', () => setFiltersExpanded($('filter-options').hidden));
$('detail').addEventListener('close', () => {
  const previous = state.selected;
  state.selected = ''; renderChallenges();
  [...$('challenge-list').querySelectorAll('button')].find(row => row.dataset.challengeId === previous)?.focus({ preventScroll: true });
});
const destinationTabs = [...document.querySelectorAll('[data-destination-tab]')];
destinationTabs.forEach((tab, index) => {
  tab.addEventListener('click', () => showDestinationTab(tab.dataset.destinationTab));
  tab.addEventListener('keydown', event => {
    const offsets = { ArrowRight: 1, ArrowLeft: -1, Home: -index, End: destinationTabs.length - 1 - index };
    if (!(event.key in offsets)) return;
    event.preventDefault();
    const next = destinationTabs[(index + offsets[event.key] + destinationTabs.length) % destinationTabs.length];
    showDestinationTab(next.dataset.destinationTab); next.focus();
  });
});
$('choose-localization').addEventListener('click', async () => {
  $('choose-localization').disabled = true;
  try { if (await api().ChooseLocalization()) await refresh(); }
  catch (error) { notice('error', String(error)); }
  finally { $('choose-localization').disabled = false; }
});
$('refresh').addEventListener('click', refresh);
$('destinations-menu-toggle').addEventListener('click', () => {
  const toggle = $('destinations-menu-toggle');
  const isSelected = state.page === 'destinations' && !state.destinationID;
  const expanded = toggle.getAttribute('aria-expanded') === 'true';
  if (isSelected) {
    toggle.setAttribute('aria-expanded', String(!expanded));
    $('destination-submenu').hidden = expanded;
    return;
  }
  if (!expanded) {
    toggle.setAttribute('aria-expanded', 'true');
    $('destination-submenu').hidden = false;
  }
  state.destinationID = '';
  showPage('destinations'); window.scrollTo(0, 0);
});
$('destination-intro-toggle').addEventListener('click', () => {
  const description = $('destination-intro'), button = $('destination-intro-toggle');
  const expanded = button.getAttribute('aria-expanded') !== 'true';
  description.textContent = expanded ? description.dataset.fullText : description.dataset.previewText;
  button.setAttribute('aria-expanded', String(expanded));
  button.textContent = expanded ? 'Read less' : 'Read more';
});
$('filters').addEventListener('submit', event => { event.preventDefault(); queryChallenges(); });
let searchTimer;
$('search').addEventListener('input', () => { clearTimeout(searchTimer); ++state.queryVersion; searchTimer = setTimeout(queryChallenges, 250); });
for (const id of ['destination', 'mission', 'category', 'mode', 'status']) $(id).addEventListener('change', () => { clearTimeout(searchTimer); if (id === 'destination') populateMissions(); state.selected = ''; queryChallenges(); });
$('clear-filters').addEventListener('click', () => { $('filters').reset(); if (state.destinationID) $('destination').value = state.destinationID; populateMissions(); state.selected = ''; queryChallenges(); });
$('history-destination').addEventListener('change', queryHistory);
$('more-challenges').addEventListener('click', () => { state.challengeLimit += 100; renderChallenges(); });
$('more-history').addEventListener('click', () => { state.historyLimit += 50; renderHistory(); });
async function poll() { await refresh(); setTimeout(poll, 2000); }
poll();
