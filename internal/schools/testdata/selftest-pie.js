// American Pie's self-test (page_test.go, TestAmericanPieRuns): it runs
// after the page's own script, drives the page from inside as a person
// would, and writes what it found into a pre element the test reads back.
(async () => {
  const out = { checks: [], errors: window.__errors };
  const check = (name, ok, got) => out.checks.push({ name, ok: !!ok, got: got === undefined ? '' : JSON.stringify(got) });
  const wait = ms => new Promise(r => setTimeout(r, ms));
  const key = k => document.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true }));
  const rows = () => [...document.querySelectorAll('#card .parts tbody .row')];
  try {
    const cs = window.commonSchools;
    const card = document.getElementById('card');
    const trail = document.getElementById('trail');
    check('the page is American Pie', document.title === 'American Pie', document.title);
    check('it starts on the whole pie', cs && cs.route().id === 'american-pie', cs && cs.route());
    const pie = cs.pie();
    check('the whole pie has the sketch\'s twelve slices', pie && pie.slices.length === 12, pie && pie.slices.length);
    check('they are one size', pie.slices.every(s => Math.abs(s.share - 1 / 12) < 1e-9), pie.slices.map(s => s.share));
    const parts = JSON.parse(document.getElementById('schools-data').textContent).lenses[0].root.parts;
    const planned = parts.filter(p => p.planned).map(p => p.id);
    const paths = [...document.querySelectorAll('#pie path.slice')];
    const grey = paths.filter(p => p.getAttribute('fill') === 'var(--rest)').length;
    check('the planned slices are grey, the built ones coloured', paths.length === 12 && grey === planned.length, { paths: paths.length, grey, planned });
    check('its table says what each holds, with no shares', rows().length === 12 && /What it holds/.test(card.textContent) && !/Share/.test(card.querySelector('thead').textContent), rows().length);
    check('its slices are named on the pie without shares', document.querySelectorAll('#pie .label .share').length === 0, document.querySelectorAll('#pie .label .share').length);

    rows().find(r => r.textContent.startsWith('Education')).click();
    await wait(60);
    check('Education opens into Common Schools\' four pies', cs.route().id === 'education' && cs.pie().slices.length === 4, cs.pie());
    check('the trail says where', /American Pie/.test(trail.textContent) && /Education/.test(trail.textContent), trail.textContent);

    cs.go('began/section-16');
    await wait(60);
    check('Common Schools\' pies open inside it', cs.pie() && cs.pie().id === 'began/section-16', cs.pie());
    check('the trail runs from the whole pie through Education', /American Pie.*Education.*How they began.*Section 16/.test(trail.textContent), trail.textContent);

    cs.go('legislative-branch');
    await wait(60);
    check('the Legislative branch opens into the House, the Senate and the laws', cs.pie().slices.length === 3, cs.pie());

    cs.go('legislative-branch/house');
    await wait(60);
    const house = cs.pie();
    check('the House opens into its divisions, the smallest folded into one', house.slices.length === 6 && house.slices[5].id.endsWith('~rest'), house.slices.map(s => s.id));
    check('its slices make a whole', Math.abs(house.slices.reduce((a, s) => a + s.share, 0) - 1) < 1e-9);
    check('its card opens the seats by party', /Who holds the House/.test(card.textContent), card.textContent.slice(0, 300));

    cs.go('legislative-branch/house/pacific/california');
    await wait(60);
    check('a split state opens into who holds its seats', cs.pie() && cs.pie().id.endsWith('/california') && cs.pie().slices.length === 3, cs.pie());
    check('its card gives its seats', /52 seats/.test(card.textContent), card.textContent.slice(0, 200));

    key('Escape');
    await wait(60);
    check('Esc goes up a step', cs.route().id === 'legislative-branch/house/pacific', cs.route());

    cs.go('legislative-branch/senate');
    await wait(60);
    check('the Senate opens into its fifths, by people', cs.pie().slices.length === 5 && /54\.2%/.test(card.textContent), cs.pie());

    cs.go('legislative-branch/laws');
    await wait(60);
    check('the laws pie: law or not', cs.pie().slices.length === 2 && /274/.test(card.textContent), cs.pie());

    if (planned.length) {
      cs.go(planned[0]);
      await wait(60);
      check('a planned slice is picked in the whole pie', cs.pie().id === 'american-pie' && cs.pie().pick === planned[0], cs.pie());
      check('its card says it is planned', /Planned/.test(card.textContent), card.textContent.slice(0, 200));
    }
    // Every built slice opens into a pie of its own.
    for (const p of parts.filter(p => !p.planned)) {
      cs.go(p.id);
      await wait(30);
      check(p.name + ' opens into its pie', cs.pie() && cs.pie().id === p.id && cs.pie().slices.length >= 2, cs.pie());
    }

    key('1');
    await wait(60);
    check('1 starts again from the whole pie', cs.route().id === 'american-pie', cs.route());
  } catch (e) {
    out.errors.push('selftest: ' + ((e && e.stack) || e));
  }
  const pre = document.createElement('pre');
  pre.id = 'selftest';
  pre.textContent = JSON.stringify(out);
  document.body.appendChild(pre);
})();
