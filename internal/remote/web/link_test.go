package web

import (
	"io/fs"
	"strings"
	"testing"
)

// linkChecks runs in Node against js/net.js: the home screen links to the
// page remote.link names, and to nothing but an http or https address.
const linkChecks = `
import { headerLink } from './js/net.js';
const fail = [];
const check = (name, ok, got) => { if (!ok) fail.push(name + ': ' + JSON.stringify(got)); };
const page = (url, label) => ({ link: { url, label } });

check('shows none without one', headerLink([]) === null && headerLink([{}, null, { link: null }]) === null, headerLink([{}]));
let got = headerLink([{}, page('https://example.com/links/', 'Alice'), page('https://example.org/', 'Bob')]);
check('takes the first machine\'s that has one', got && got.url === 'https://example.com/links/' && got.label === 'Alice', got);
got = headerLink([page('https://example.com/links/')]);
check('calls it Links without words of its own', got && got.label === 'Links', got);
got = headerLink([page('javascript:alert(1)', 'Bad'), page('data:text/html,hi', 'Bad'), page('not an address', 'Bad'), page('http://example.net/', 'Fine')]);
check('links to nothing but http and https', got && got.url === 'http://example.net/' && got.label === 'Fine', got);
check('takes no address that isn\'t a string', headerLink([{ link: { url: 7 } }]) === null, headerLink([{ link: { url: 7 } }]));

if (fail.length) { console.log(fail.join('\n')); process.exit(1); }
console.log('ok');
`

func TestTheHomeScreenLinksOnlyToAWebPage(t *testing.T) {
	runInNode(t, linkChecks)
}

// The link sits in the home screen's header, and opens outside the app.
func TestTheHomeScreenDrawsItsLinkInTheHeader(t *testing.T) {
	b, err := fs.ReadFile(FS, "app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(b)
	for _, want := range []string{
		"headerLink(all.map((c) => c.header))",
		"refs.link = h('a', { class: 'bar-link', hidden: true, target: '_blank', rel: 'noopener noreferrer' })",
		"refs.needsPill, refs.link),",
	} {
		if !strings.Contains(app, want) {
			t.Errorf("app.js lacks %q", want)
		}
	}
	if css, _ := fs.ReadFile(FS, "app.css"); !strings.Contains(string(css), ".bar-link {") {
		t.Error("app.css doesn't draw .bar-link")
	}
}
