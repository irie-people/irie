package web

import "testing"

// tabChecks runs in Node against js/ui.js: the keys that move the keyboard
// along a tab list, as WAI-ARIA's tabs pattern has them (Roots' principles
// §4.6). tabList, which binds them to a row, needs a page; the keys it
// follows are these.
const tabChecks = `
import { tabKey } from './js/ui.js';
const fail = [];
const check = (name, ok, got) => { if (!ok) fail.push(name + ': ' + JSON.stringify(got)); };
check('moves right and left', tabKey('ArrowRight', 0, 3) === 1 && tabKey('ArrowLeft', 2, 3) === 1, [tabKey('ArrowRight', 0, 3), tabKey('ArrowLeft', 2, 3)]);
check('goes round from the ends', tabKey('ArrowRight', 2, 3) === 0 && tabKey('ArrowLeft', 0, 3) === 2, [tabKey('ArrowRight', 2, 3), tabKey('ArrowLeft', 0, 3)]);
check('goes to the ends', tabKey('Home', 2, 5) === 0 && tabKey('End', 1, 5) === 4, [tabKey('Home', 2, 5), tabKey('End', 1, 5)]);
check('takes up and down in a vertical list', tabKey('ArrowDown', 0, 3, true) === 1 && tabKey('ArrowUp', 0, 3, true) === 2, [tabKey('ArrowDown', 0, 3, true), tabKey('ArrowUp', 0, 3, true)]);
check('leaves up and down to a row, and left and right to a column', tabKey('ArrowDown', 0, 3) === -1 && tabKey('ArrowRight', 0, 3, true) === -1);
check('leaves other keys alone', tabKey('Enter', 0, 3) === -1 && tabKey(' ', 1, 3) === -1 && tabKey('Tab', 1, 3) === -1);
check('does nothing off a tab or in an empty list', tabKey('ArrowRight', -1, 3) === -1 && tabKey('Home', 0, 0) === -1);
check('stays on the one tab of a list of one', tabKey('ArrowRight', 0, 1) === 0 && tabKey('ArrowLeft', 0, 1) === 0);
if (fail.length) { console.log(fail.join('\n')); process.exit(1); }
console.log('ok');
`

func TestTabListsMoveAsTheTabsPatternSays(t *testing.T) {
	runInNode(t, tabChecks)
}
