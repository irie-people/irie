# Changelog

## [1.15.0](https://github.com/irie-people/irie/compare/v1.14.1...v1.15.0) (2026-12-14)


### Features

* **demo:** film with every desktop in sight when the user asks ([5ffce51](https://github.com/irie-people/irie/commit/5ffce5107bf3025fe6c23844f26a4a6132da6eb5))
* **local:** offer every local model when a jot is made, the ones no task can run on apart ([dee1a1e](https://github.com/irie-people/irie/commit/dee1a1e6120e9e8e4aa2a051de688c245e3a1aea))
* **mac:** fork a session onto another agent and model from its card menu ([#73](https://github.com/irie-people/irie/issues/73)) ([174c2f7](https://github.com/irie-people/irie/commit/174c2f720396c18ea9cfa93b4b4dc97e5a40374a))
* **mac:** offer Fable 5.2 in the new-task sheet and agent settings ([#65](https://github.com/irie-people/irie/issues/65)) ([0654f69](https://github.com/irie-people/irie/commit/0654f691c418a1ea8939e50ef92f138aa9321e15))
* **mac:** show where a row of chips hides more, and keep the picked one in view ([10f5ad3](https://github.com/irie-people/irie/commit/10f5ad36131ddf32e90efa501523a4d5e4d3bd70))
* **panes:** let :open show a file on the plugin card that opens it ([9742ced](https://github.com/irie-people/irie/commit/9742cedd35772dd77876199518466abe8bb7802b))
* **panes:** show a plugin's web pane on a card beside a session ([9742ced](https://github.com/irie-people/irie/commit/9742cedd35772dd77876199518466abe8bb7802b))


### Bug Fixes

* **core:** a boost holds the others back only while it works, and what a held tool lets go comes out ([#70](https://github.com/irie-people/irie/issues/70)) ([026da63](https://github.com/irie-people/irie/commit/026da63d32ab9ad5af8825c36949c8213b067e1a))
* **mac:** keep picked chips at their heavier width, so a pick moves nothing after it ([#67](https://github.com/irie-people/irie/issues/67)) ([10f5ad3](https://github.com/irie-people/irie/commit/10f5ad36131ddf32e90efa501523a4d5e4d3bd70))
* **mac:** show Permissions for agents on a local model in Settings ([9742ced](https://github.com/irie-people/irie/commit/9742cedd35772dd77876199518466abe8bb7802b))

## [1.14.1](https://github.com/irie-people/irie/compare/v1.14.0...v1.14.1) (2026-12-14)


### Bug Fixes

* **core:** find a Linux tmux server by the name it gives itself ([f97a1bf](https://github.com/irie-people/irie/commit/f97a1bfce31cd3fd4430215b09399b02ceaa18a9))
* **core:** give back the machine's turn before a lessons draft shows as ended ([2a782f3](https://github.com/irie-people/irie/commit/2a782f3aef5971a7a4de8ac21918f60d44274759))
* **core:** keep new_tabs = "next" sessions in the order they started ([e4cc63c](https://github.com/irie-people/irie/commit/e4cc63c4009f688587ba87108606099fcd167781))
* **filetx:** lock and sync on Windows too, so Irie for Windows builds again ([04d4dd7](https://github.com/irie-people/irie/commit/04d4dd72a196556374162992143c413085263cc4))
* **raphael:** leave a cache folder's own block out of what a clean frees ([9c0d27a](https://github.com/irie-people/irie/commit/9c0d27a9359b8850e6307d72d4a460225f5d4a9c))
* **rebrand:** leave the site's pages alone in a copy that has pruned their packages ([7f9a703](https://github.com/irie-people/irie/commit/7f9a703a1ea423b79b16ee85d0eb1b788e00edc7))
* **rebrand:** write the copy's own site pages, so a renamed copy's checks pass ([dac7c56](https://github.com/irie-people/irie/commit/dac7c56088c57f4926946c2aed5f5e7b5494c0c7))
* **tools:** name a landed pull request's changes in its merge, for release-please ([df2784b](https://github.com/irie-people/irie/commit/df2784b7dacec4e597a550f46e5213c67f47d344))
* **vpn:** say where Mullvad VPN's app comes from when its CLI is missing ([794df6a](https://github.com/irie-people/irie/commit/794df6afba275ff04b804778d0784f280cea26f5))
* **web:** give the web apps' tab rows the keys, name and focus of tabs ([f59f7cd](https://github.com/irie-people/irie/commit/f59f7cdb96b64b01dfaa7dc2d6d92af3afb783d5))

## [1.14.0](https://github.com/irie-people/irie/compare/v1.13.0...v1.14.0) (2026-12-14)


### Features

* **agents:** give the user's plain tasks to their orchestrator first, and hand on their words by id ([5826345](https://github.com/irie-people/irie/commit/5826345d2670aa82b8d5bed2ce6004aec0ae7a8e))
* **agents:** let an arch agent be a named agent with a night of its own ([66694ef](https://github.com/irie-people/irie/commit/66694efc5476595d67dd0e078050eff9d5400566))
* **agents:** let the user move a request that came through the front door ([d623e0b](https://github.com/irie-people/irie/commit/d623e0b570491d647011b685351e96bbb6244c8a))
* **agents:** put the arch agents in the user's order of the nights, and sleep again after the user comes back ([f7555f7](https://github.com/irie-people/irie/commit/f7555f7746353f0e61ace18f80925a60d827355e))
* **agents:** run the user's named agents, with their nights, a fresh wake and their words ([ef6d726](https://github.com/irie-people/irie/commit/ef6d726b0cdac3bd5fdb34d0b45b138e9db0e3e1))
* **agents:** sleep the named agents in the user's order, the first before the arch agents ([b95a026](https://github.com/irie-people/irie/commit/b95a0265f84fc6a429283faa83b6ccef00d9b591))
* **arch:** let the arch agents sleep each night on local models, at no token cost ([f742b74](https://github.com/irie-people/irie/commit/f742b74f11079308b83930f21629dd991066a996))
* **fork:** carry a conversation into a session on another harness as text ([822575e](https://github.com/irie-people/irie/commit/822575e32008e18c588d2be2b4bc39747e6e23eb))
* **remote:** let the phone app's home screen link to a page of your own, from remote.link ([234b4d7](https://github.com/irie-people/irie/commit/234b4d789783b19f0d09df11a18e87f15eec4c45))
* **remote:** serve the phone's setup page on the app's own port, and log failed handshakes ([9d6ac91](https://github.com/irie-people/irie/commit/9d6ac917d84299fa80d47010e2900d9f8efab6f2))
* **sleep:** let a night job say not yet with exit 75, leaving its night unspent ([063775a](https://github.com/irie-people/irie/commit/063775ae5889176c7d241e43a6dac5c14ca7b438))


### Bug Fixes

* **agents:** a busy card stops holding back the nights after its own ([5a17dfc](https://github.com/irie-people/irie/commit/5a17dfc8e44a028a9059e399f03668f6535d38b4))
* **agents:** keep the front door out of the orchestrator's night, and wake its resting card by day ([76169c5](https://github.com/irie-people/irie/commit/76169c580fafaabf649f10af63198e003899f892))
* **agents:** name the product through brand at the front door, and claim words to hand on in one step ([6ffeed8](https://github.com/irie-people/irie/commit/6ffeed8df969511c683adec4d318a44a4e9cc10e))
* **agents:** name the product through brand in the config's refusals, and give the wire the night's rest ([c49dbf9](https://github.com/irie-people/irie/commit/c49dbf92b3d81f5659be41f1f593d301244bfeba))
* **agents:** read a night run by hand, and of a day's nights the one written last ([aaa0c6c](https://github.com/irie-people/irie/commit/aaa0c6c9d79157310a3dd55591b0e71d242952ff))
* **arch:** keep the local council's model call out of the wire, which Windows links ([cbbac33](https://github.com/irie-people/irie/commit/cbbac33f3db2c310f2e2fc8929637a7ba42fd8be))
* **config:** accept a named agent as spawn.default_profile ([d323da2](https://github.com/irie-people/irie/commit/d323da2f53be7702bc9a30019a7d217d8c2586d9))
* **plugins:** leave a helper's status file out of its plugin's pin ([8ab4e0e](https://github.com/irie-people/irie/commit/8ab4e0e59e30a1a7fb7742fccd93a06a53e86f8c))
* **remote:** keep js/zen.js in the phone app's offline copy, so it opens without its machine ([e3e2dc4](https://github.com/irie-people/irie/commit/e3e2dc4bf780290c07a416bf73070c140371b448))
* **sleep:** let a card waiting on the user never hold a night ([ef6a8fb](https://github.com/irie-people/irie/commit/ef6a8fb355c842484ff575b788faa287fa723697))
* **sleep:** make the arch agents sleep every night, trying again after a fault and before other night jobs ([5187d5c](https://github.com/irie-people/irie/commit/5187d5c80574bdd62661c82d7ed2a8db514157b8))
* **sleep:** say the agents sleep whether the user is at the computer or not when trod.away is 0 ([605e395](https://github.com/irie-people/irie/commit/605e395c606ea2440435cf8d67ba503414e8de12))
* **tools:** live.sh checks each agent's own process, not only its host ([5e0ac9a](https://github.com/irie-people/irie/commit/5e0ac9a55f2b5043a249f4224a66547546ae58ab))

## [1.13.0](https://github.com/irie-people/irie/compare/v1.12.0...v1.13.0) (2026-12-06)


### Features

* **sidebar:** put sessions under a lead, drawn under its card like its helpers ([c8749e7](https://github.com/irie-people/irie/commit/c8749e7af9c8163862b49bd622ce79beaa335d16))
* **tools:** live.sh --no-app installs all but Irie.app, for a Mac without Xcode ([b4299a9](https://github.com/irie-people/irie/commit/b4299a9080820788da128f0d399d4fa843ed17e6))


### Bug Fixes

* **core:** keep a session five seconds while its pane is missing from tmux's list ([eab2b5d](https://github.com/irie-people/irie/commit/eab2b5dcfffbd6074242b4a5e62a3e64c3b5a8e6))
* **tools:** read a dead pane's pid as 0 in live.sh, so tmux 3.8 raises no false alarm ([99b7cae](https://github.com/irie-people/irie/commit/99b7caef18f1039bede847be4cc15a277818dc0d))

## [1.12.0](https://github.com/irie-people/irie/compare/v1.11.0...v1.12.0) (2026-12-03)


### Features

* **peer:** put the post-quantum key exchanges first on every ssh to a peer ([57ca670](https://github.com/irie-people/irie/commit/57ca670af60436e05330e44602ef3acb3cbce9bf))
* **remote:** pad every push to one length ([ebe5c05](https://github.com/irie-people/irie/commit/ebe5c0552286b2b2c134428763a95a8b7d2a05f8))
* **remote:** take no link below TLS 1.3, and say what each device agreed ([3255ba3](https://github.com/irie-people/irie/commit/3255ba31d7219f19713cbbec0aa8b8fe4a4551c7))
* **schools:** a pie's unit is singular for one, whatever the unit ([121d037](https://github.com/irie-people/irie/commit/121d037f170dc5118ec8fbfbd86a0df2da4be182))
* **schools:** add abortion to American Pie's moral shifts ([6d184c0](https://github.com/irie-people/irie/commit/6d184c0db84538abfb3a1cfb3ef23fc316e658c9))
* **schools:** add GAO's count of state laws on abortion coverage ([f3ae8eb](https://github.com/irie-people/irie/commit/f3ae8eb47ef74f1bcddf6d234916d707562bd5e9))
* **schools:** add lobbying to American Pie's Politics ([fe841dc](https://github.com/irie-people/irie/commit/fe841dcd397050c84d9c4d56f2bc3fc00000db43))
* **schools:** add the states' laws to Manufactured racism ([c868d9b](https://github.com/irie-people/irie/commit/c868d9bb98e3e3d31ed3590a65345026e61b31f9))
* **schools:** American Pie, the whole pie and its Legislative branch ([6bc79e3](https://github.com/irie-people/irie/commit/6bc79e3eee48822cd407cbdd4fb13890c3b7f058))
* **schools:** American Pie's American culture ([6a3f42f](https://github.com/irie-people/irie/commit/6a3f42f4ae783906d4a897a62394203e140d4742))
* **schools:** American Pie's Drugs, legal and federal ([227c2b1](https://github.com/irie-people/irie/commit/227c2b13afc6f1cc7d5da97023130f3e528240c0))
* **schools:** American Pie's Executive branch ([d774542](https://github.com/irie-people/irie/commit/d774542cd7b65b0358bd7142d32dfce7bb4ef96b))
* **schools:** American Pie's Historical life-changing events ([73abd70](https://github.com/irie-people/irie/commit/73abd702c0a11147210e3b9ec284a031edc12a92))
* **schools:** American Pie's Industrial military complex ([2b103b7](https://github.com/irie-people/irie/commit/2b103b7d17b2ad73a7c7cae8b75542ab1735069a))
* **schools:** American Pie's Judicial branch ([1dcc570](https://github.com/irie-people/irie/commit/1dcc570be11e0f3a021d28fc39df251346e2e9bb))
* **schools:** American Pie's Manufactured racism ([adcdade](https://github.com/irie-people/irie/commit/adcdade105c13cc45b36fce7630c29437e2c7f13))
* **schools:** American Pie's Moral shifts through time ([3b9c489](https://github.com/irie-people/irie/commit/3b9c489d636eefbcfe617eeae49d0fe61fd5f682))
* **schools:** American Pie's Politics ([6d48e73](https://github.com/irie-people/irie/commit/6d48e73e3553b409754fa47dce9fc8e055544340))
* **schools:** American Pie's Race ([6b033cc](https://github.com/irie-people/irie/commit/6b033ccf85314e478e021c01f252d877ebc50ae8))
* **schools:** Common Schools, America's public schools as pies that open into smaller ones ([7dbc956](https://github.com/irie-people/irie/commit/7dbc9565e7d50f736881dcdc0b9c93c051461d6d))
* **schools:** date the charters' 42 ideas in American Pie's events ([ccc4dcb](https://github.com/irie-people/irie/commit/ccc4dcb43bdf209d036a65df97cce2b058a81387))
* **schools:** name the candidates in American Pie's Politics ([7d545e9](https://github.com/irie-people/irie/commit/7d545e9ee7019c10ff0092496293c04ea9b1c81f))
* **schools:** name the district judges in American Pie's Judicial branch ([853cf1f](https://github.com/irie-people/irie/commit/853cf1f2587ca514962d2c2ddf90d3567f78129a))
* **schools:** name the justices and judges in American Pie's Judicial branch ([259db9b](https://github.com/irie-people/irie/commit/259db9b2e2f066b68cb623525f8bdab5a058a9d9))
* **schools:** name the members of Congress in American Pie ([55a7593](https://github.com/irie-people/irie/commit/55a7593bea87bf85e8b3aa6791766bb09f40b6dc))
* **schools:** name the officials in American Pie's Executive branch ([69e10b1](https://github.com/irie-people/irie/commit/69e10b186bc991846e55169c9f12e0215161c7a2))
* **schools:** the school week, Common Schools' fifth pie ([cb5b3ed](https://github.com/irie-people/irie/commit/cb5b3edb46167fa7e540a92af79124ff8311038d))


### Bug Fixes

* **charters:** say most links quote both texts, as 69 of 76 do ([4d07d2b](https://github.com/irie-people/irie/commit/4d07d2b63c99d6e3b3a24f79c9c451812d925027))
* **peer:** put the hybrids first within each peer's own ssh key exchanges ([23a53bc](https://github.com/irie-people/irie/commit/23a53bc6dd808262f82c541eae95d881ae3ecc9b))
* **remote:** pad pushes to a length every push service takes ([167d496](https://github.com/irie-people/irie/commit/167d4963166afa312fe6c60a215f2ab43c485bbe))
* **remote:** record a weaker key exchange at once and log only what is kept ([2568d1c](https://github.com/irie-people/irie/commit/2568d1c14f8d61e3bcbd933e953099ae22bf080d))
* **schools:** a page carries only the sources its own pies name ([b024f63](https://github.com/irie-people/irie/commit/b024f63485ca1818c4325a4a0e4d6954b00cc934))
* **schools:** Mirabelli held for the parents who seek religious exemptions ([df1380a](https://github.com/irie-people/irie/commit/df1380a80e35c95c0de8d618742953835eea205e))
* **schools:** name the product through brand in American Pie's strings ([16bd971](https://github.com/irie-people/irie/commit/16bd971129c16eb97f783f0acdc08773de980ca4))
* **schools:** the whole pie stops counting built slices once all are ([acd8893](https://github.com/irie-people/irie/commit/acd88932233111d3170574072dba064d1ce38bdd))

## [1.11.0](https://github.com/irie-people/irie/compare/v1.10.1...v1.11.0) (2026-11-24)


### Features

* **charters:** explore the charters as a graph, in a window of their own ([61f859c](https://github.com/irie-people/irie/commit/61f859c56d19648147d074c7863d23e41b15b5a5))
* **charters:** name the Charters Graph in the plugin and the Plugins menu ([7e127e9](https://github.com/irie-people/irie/commit/7e127e95717786e30487f8ed103c34e036f62bbc))
* **charters:** the map on the web, on the site and on a site of its own ([a0cf8ba](https://github.com/irie-people/irie/commit/a0cf8bac279e16aae59afe64f8c10f086435e4a3))

## [1.10.1](https://github.com/irie-people/irie/compare/v1.10.0...v1.10.1) (2026-11-23)


### Bug Fixes

* **check:** let a pruned copy's docs name the plugins it took out ([3cc9d3b](https://github.com/irie-people/irie/commit/3cc9d3bff6596737939ce6f45d1bdd8ecb7b8508))
* **ipc:** keep the lessons' code out of the wire types, so Irie for Windows builds again ([ab74b82](https://github.com/irie-people/irie/commit/ab74b82698214f1f772bceecebce3e2cdc796880))

## [1.10.0](https://github.com/irie-people/irie/compare/v1.9.1...v1.10.0) (2026-11-23)


### Features

* **ab:** check a rewrite against a gold build with irie ab ([2b1e0c9](https://github.com/irie-people/irie/commit/2b1e0c984d3278f6b38da5aee5b0f29fe1b78de8))
* **ab:** say when the times measure the machine as much as the builds ([48ccafc](https://github.com/irie-people/irie/commit/48ccafcd01b7d591211784f876f5025d5fa32d31))
* **arch:** Mikael's door weighs stripping the quarantine mark and switching Gatekeeper off ([ce09cf1](https://github.com/irie-people/irie/commit/ce09cf1a92c4e868ac182560881f8374ce733cbc))
* **arch:** Raguel holds a council that tallies agents' work and brings plans ([a2e0be7](https://github.com/irie-people/irie/commit/a2e0be7ff0e79ea6e84bb33454f9f415daaf5db3))
* **bench:** give a bench its own timeout ([93b9ff0](https://github.com/irie-people/irie/commit/93b9ff0795b8ff4f7c119fa279e075e6823d9c24))
* **bench:** start each run from a copy of a repo with --from ([0dadac6](https://github.com/irie-people/irie/commit/0dadac6254888ae452957ddcb67c2facafd9a7b7))
* **brand:** name the arch agents through the brand ([7c9424d](https://github.com/irie-people/irie/commit/7c9424d8dc9ad558cd96b09e2dc248ee5355a96a))
* **chain:** seal the sidebar's chain at rest under a key the Keychain keeps ([b0a9f29](https://github.com/irie-people/irie/commit/b0a9f29ed76e0301a1d50a2d966432f85147e737))
* **chat:** :chat lists the newest mentions, a line each ([cbc712a](https://github.com/irie-people/irie/commit/cbc712aef23e564464b9f81b4d8b9d6ee3be6b20))
* **chat:** Discord beside your sessions, through a bot of yours, with drafts agents write and you send ([c06db88](https://github.com/irie-people/irie/commit/c06db88c22d67eeb2aeca3687a20d5bc163a1a52))
* **chat:** hear mentions and DMs as they come, through Discord's Gateway and Slack's Socket Mode ([60bcba9](https://github.com/irie-people/irie/commit/60bcba9d8b42007e0fc0ffb8089380a646d25c04))
* **chat:** irie chat add takes a bot's token from a Keychain item you keep ([f9ba6dc](https://github.com/irie-people/irie/commit/f9ba6dcbc75bfa6cd6c38f4823096fb3454720ee))
* **chat:** Slack, through an app of yours, with the same rules for agents ([55f9847](https://github.com/irie-people/irie/commit/55f9847418677ae6954215ae4c2ade6f0919f186))
* **check:** fail on a doc's stale path and on coverage under its floor ([5d24050](https://github.com/irie-people/irie/commit/5d24050507a397a908597ac5f43c9064cefc7802))
* **close:** say so before closing a card whose commits never reached live ([87a4adb](https://github.com/irie-people/irie/commit/87a4adb4dfb892c85966f7f552ad62be3bd070a7))
* **core:** Gabriel turns away searches of the whole disk or home folder ([68a880e](https://github.com/irie-people/irie/commit/68a880e95f9dbfd640794cf9017aea532c2838a7))
* **core:** hold new sessions while the disk is under the swap's floor ([9765a6b](https://github.com/irie-people/irie/commit/9765a6b1512aecafe1efa67c618b2576d5a8b3bd))
* **core:** keep the sidebar's organisation as a chain of SHA-512 versions ([8ae7df9](https://github.com/irie-people/irie/commit/8ae7df9bac9aaa1cd5d2812c525f178de85abda0))
* **core:** Mikael asks before an agent changes what your own git runs ([da2b6bd](https://github.com/irie-people/irie/commit/da2b6bd32d87c3e06e630842aefd6d7666978383))
* **core:** rest idle cards to free memory, and bring them back resting after a restart ([24e8d49](https://github.com/irie-people/irie/commit/24e8d49f213ea7016b5cf114d451796fa3aa81b8))
* **core:** send a task to the top, first in Pinned and boosted ([24f56fc](https://github.com/irie-people/irie/commit/24f56fc8bd2710e7ce6fdf70414a70055def14be))
* **dog:** hold a jot to its own irie ab verdicts ([053f937](https://github.com/irie-people/irie/commit/053f9373fd69b9b417319797d500fd55f479687e))
* **find:** look sessions up by what they did, by words and by meaning ([14dec99](https://github.com/irie-people/irie/commit/14dec992d07fae25ae2b677db35413fc173a019a))
* **founding:** four more charters, from the European Convention to the Disabilities Act ([2296385](https://github.com/irie-people/irie/commit/22963858e0a4cb6e9fbe69c27da581ecd4325091))
* **founding:** seven more charters, from the Petition of Right to India's Right to Information Act ([0bc181f](https://github.com/irie-people/irie/commit/0bc181f0bbab85fe3534cc6ea577f3618cf39842))
* **founding:** six more charters, from the Body of Liberties to the Voting Rights Act ([b6956e6](https://github.com/irie-people/irie/commit/b6956e6a4c3b41b86c1c6e754211c610d17335a9))
* **founding:** six more charters, from the statute book's Magna Carta to the UK's Freedom of Information Act ([39ac2c8](https://github.com/irie-people/irie/commit/39ac2c8ba11d1666836116844f0618dfe01f6dce))
* **founding:** the charters, ten texts of rights on one chain with the links between them ([7e01372](https://github.com/irie-people/irie/commit/7e013723112e56b4c01854e97648ab1fdcff6f26))
* **founding:** the founding documents, verified, as a skill and a Founding tab ([c099c0b](https://github.com/irie-people/irie/commit/c099c0b0607a848d30ba911dd527124f10571d7a))
* **founding:** the Freedom of Information Act, and the texts on a local chain ([f7d6bc1](https://github.com/irie-people/irie/commit/f7d6bc1b260f8b9c7e55c161c4c61e8b1dc73564))
* **founding:** the Mayflower Compact, the Refugee Convention and the Disabilities Convention ([05ec511](https://github.com/irie-people/irie/commit/05ec51165ae0ed6d52d186d7935a32cd37ee9d46))
* **founding:** the UN Charter and the Convention on the Rights of the Child ([8261867](https://github.com/irie-people/irie/commit/82618672cb1b8fe1003e145e0fef2a7c6472d149))
* **habits:** rank what failed most, with what worked next ([3864473](https://github.com/irie-people/irie/commit/38644738c2e58d3bae19ab4854cf88d405cab483))
* **host:** leave your shell in a session's terminal once its agent exits ([9bd0171](https://github.com/irie-people/irie/commit/9bd017132ed329a577add2b057f3ae0ddf8f7feb))
* **jammin:** a jam box for your music, from Spotify through an app of yours and the Music app ([271f49e](https://github.com/irie-people/irie/commit/271f49e23449159f0f9218f0f0e109cc0531f6ca))
* **jammin:** your music files, and the Spotify app on this Mac with no account ([ec76d81](https://github.com/irie-people/irie/commit/ec76d81ffd64f7d69966ee3695153408791f9544))
* **learn:** a tour of the project's docs in the Teach tile ([405affa](https://github.com/irie-people/irie/commit/405affa13496724ed722ea21053e3bc4eb38e110))
* **learn:** an explanation reads the project's own docs first ([6b2cb4f](https://github.com/irie-people/irie/commit/6b2cb4f84be9e9a943a23c6a1a0c5263afcdee6d))
* **learn:** chat with the Teach tile's pictures, kept as files ([fdd4128](https://github.com/irie-people/irie/commit/fdd4128e91f072590fbd12e96e3b4593c5d3c20e))
* **learn:** the Teach tile, pictures of what you ask on a local model ([c3a9b9d](https://github.com/irie-people/irie/commit/c3a9b9dcbca1e679d5951bf5ee72f83140bfa853))
* **ledger:** price each model call at the list price of its day ([426f4c4](https://github.com/irie-people/irie/commit/426f4c48d2d8f5e392d32f83d8906285320eab61))
* **lessons:** turn what agents fail at most into lessons the user picks ([9114b9d](https://github.com/irie-people/irie/commit/9114b9dcbbfb5c680a98a80071bad524d830bba3))
* **live:** say where an install's time went, phase by phase ([85abbab](https://github.com/irie-people/irie/commit/85abbabdb9e5d558035833f9065f635b2563e107))
* **local:** a local session in a scratch folder keeps its findings in notes.md ([04432af](https://github.com/irie-people/irie/commit/04432afa35845127341df792d31d12f83b19dd16))
* **local:** load no model on this computer while local.here is false ([80edeb1](https://github.com/irie-people/irie/commit/80edeb1a511907fa6ea0d3c4689a653c39d756a0))
* **local:** start the llama-server again when its settings change ([6e3c923](https://github.com/irie-people/irie/commit/6e3c923781cd4e489ed1e03ac75f993ef3e66e5b))
* **mac:** a look-ahead at keys, an alert-like pop-up of what each key does next ([8f5d243](https://github.com/irie-people/irie/commit/8f5d243cd348cce33eedec40407e4e78ae08ad20))
* **mac:** a tree of fn keys, and Fn+X Fn+L Fn+R reverses the layout ([6803eb8](https://github.com/irie-people/irie/commit/6803eb853907f8e1c079454ef1f73550c8c269bd))
* **mac:** a Vault card for the Obsidian vault, opened from the Notes panel ([1ca6afd](https://github.com/irie-people/irie/commit/1ca6afd450163c2dec25d48eb3fb3220f0ede181))
* **mac:** leave a plugin's Swift code out of a build without it ([9cfdf5f](https://github.com/irie-people/irie/commit/9cfdf5f83f3ca4486ee2c25055802190aacee7ca))
* **mac:** make a Markdown file pretty beside its editor in the code card ([f7d0b23](https://github.com/irie-people/irie/commit/f7d0b23c201ccbef79218802d445e9f69960ead1))
* **mac:** make zen calm, with one offer at a time and your zen's history ([ad88c35](https://github.com/irie-people/irie/commit/ad88c352f93891683192d96731b52197a0cea12e))
* **mac:** name the arch agents through the brand ([31947eb](https://github.com/irie-people/irie/commit/31947ebae6fbb786fc8e75c5d905748d77039f55))
* **mac:** read a vault note as Obsidian's Reading view, ticks and embeds too ([17610cb](https://github.com/irie-people/irie/commit/17610cb0b104bbfcfea9ecf671a7cd3e2e4f3b09))
* **mac:** send a jot to the top from the task bar ([aa092b8](https://github.com/irie-people/irie/commit/aa092b87d9cebff2330e749dd48e1abec5e345e8))
* **mac:** Settings › Alerts, for macOS's own alerts and what Raffi found of them ([359c606](https://github.com/irie-people/irie/commit/359c606b1fe71f4b2e86e37108d737dd63786ef6))
* **mac:** the Chat tab: drafts to send, channels to read and post in, mentions as they come ([d288a4c](https://github.com/irie-people/irie/commit/d288a4c894865972cb5b49e810c0d723e6a05d09))
* **mac:** the Jammin tab plays your music files, and Spotify through its app ([ecb6075](https://github.com/irie-people/irie/commit/ecb60756d74f9ebf539b14b702bd62602d2706e0))
* **mac:** the Jammin tab, your jam box, with a Spotify sign-in Bitwarden fills ([fdab957](https://github.com/irie-people/irie/commit/fdab957d582701b98805fca425273e702ece5acb))
* **mac:** the Teach tile sits over the terminal, moves and resizes ([3437267](https://github.com/irie-people/irie/commit/34372678a21965521b1bb1ee1a1d2a038e244d2c))
* **materialize:** choose the local model that makes cards (materialize.model) ([d0a1640](https://github.com/irie-people/irie/commit/d0a1640e39c31c8b8b5cd49ebfc4abd3ff1fb0bc))
* **materialize:** draw a session's card in a terminal with ctl materialize --session ([338a72d](https://github.com/irie-people/irie/commit/338a72d3b8784baf646bd40728a7c51900de7168))
* **materialize:** keep the cards a model made, remade only when out of date ([87bf8bc](https://github.com/irie-people/irie/commit/87bf8bcef407aac21315ad73605f38fde26ba60c))
* **materialize:** make cards on a local model, and ask with irie ctl materialize ([6a1fc01](https://github.com/irie-people/irie/commit/6a1fc011fcc0de9baddf721e777d747509b4dda2))
* **materialize:** show where a session stands, in a card over its message box ([2992bb1](https://github.com/irie-people/irie/commit/2992bb1d827297f3e1cf832f164c78680a411d02))
* **obsidian:** keep the notepad in an Obsidian vault too, both ways ([9bd3675](https://github.com/irie-people/irie/commit/9bd36754e80f0819beff00ceece582cdc5ea4e68))
* **phone:** zen in the phone's web app ([3c07fa8](https://github.com/irie-people/irie/commit/3c07fa893eeae08db6d5a6e89d2e0ac3c88ae3a4))
* **plugins:** a plugin of your own brings a word for the task bar ([94caff5](https://github.com/irie-people/irie/commit/94caff515ed0e9e5c24f9275f119ecfd2ab6289b))
* **plugins:** give agents' sessions skills and tools of your own ([83d9517](https://github.com/irie-people/irie/commit/83d9517b6bfecdec4ffb8703e14dbcc3cbccc179))
* **plugins:** what you turned on is what runs ([f4648f8](https://github.com/irie-people/irie/commit/f4648f8feb4212fcd2ccdf25101c7fda766403ef))
* **raphael:** flag what agents leave running ([2ab4595](https://github.com/irie-people/irie/commit/2ab459595eee1c4bdb99784542d13b2b7eddc840))
* **raphael:** keep the swap's buffer free, and tell of a kernel panic ([fc7e109](https://github.com/irie-people/irie/commit/fc7e1092a70f875544081ff40b53db69ce8c6078))
* **raphael:** look at macOS's own alerts and the access it asks for, and keep their style ([6047f2d](https://github.com/irie-people/irie/commit/6047f2d68ca4d5eeb7dd4cbf4cda6c02321e56cf))
* **remote:** list the phone's sessions as the Mac's sidebar does, in the space it shows ([7de0bb7](https://github.com/irie-people/irie/commit/7de0bb74d14f9c9ba6e2eea9bb7692138556aa7f))
* **spaces:** a spawn names its space, made when none has the name ([11230d2](https://github.com/irie-people/irie/commit/11230d2e383a46273896e55a2749eae9c65723bb))
* **sysload:** read the room the swap has to grow into ([bfe27dc](https://github.com/irie-people/irie/commit/bfe27dc71a7520e2416c1bbabd19ef3e08a94d76))
* **testrunner:** measure each package's coverage as go test -cover does ([a0e7a1c](https://github.com/irie-people/irie/commit/a0e7a1cbc2a4a65ab0a50520aa2822446ecaadf0))
* **tools:** find code by its declarations and rank agents' calls ([08fef63](https://github.com/irie-people/irie/commit/08fef638746b0e7373abfd524330ba7a12d299a6))
* **tools:** prune the plugins a copy leaves out from its source ([8887300](https://github.com/irie-people/irie/commit/8887300e14144a16eb4146f782f02cc4c003c320))
* **tools:** read several sections of a doc in one tools/doc.sh call ([b4aac00](https://github.com/irie-people/irie/commit/b4aac00ab1f972b56a70afefbe64959ef1af0d66))
* **tools:** rename a clone to test a company's copy ([1ff2a70](https://github.com/irie-people/irie/commit/1ff2a702e01be51742704db49d5eb9ffae67ac29))
* **ui:** zen in the terminal sidebar, each client holding its own ([6e82140](https://github.com/irie-people/irie/commit/6e82140cbe89ae7073a297b6f30adfc186bc3867))
* **yoink:** download a video, or its sound, from a link, from anywhere in Irie ([4794aab](https://github.com/irie-people/irie/commit/4794aabc93c2356c7dedc7ac6c2f4dde09d2ebf9))
* **zen:** keep your zen as versions and offer one calm thing at a time ([a2b4780](https://github.com/irie-people/irie/commit/a2b47808fe898f3cbba1e2601f71ad3c911b6e78))
* **zen:** keep your zen's versions sealed in a vault ([0524550](https://github.com/irie-people/irie/commit/0524550889a97b5aef731d36752e33ccb398bd29))
* **zen:** offer a rest at a pause, sooner late at night ([7d85211](https://github.com/irie-people/irie/commit/7d852117be8262d00922b9ff532f3beb0b2e91be))


### Bug Fixes

* **ab:** name irie ab's scratch folder by the brand ([be11f3f](https://github.com/irie-people/irie/commit/be11f3fe7d99f762d920f5ad6ffd8c039a664079))
* **arch:** name the product through brand in the council and habits ([8323529](https://github.com/irie-people/irie/commit/8323529f7a371677728a01077759fdd7d32156c1))
* **bench:** name a bench's folders bench-5-run-2, not irie-bench-run-2-of-4 ([5718da4](https://github.com/irie-people/irie/commit/5718da46170e53c9a8598279e75bfe6a24df2d01))
* **brand:** name the arch agents through the brand in lessons and rest ([c9c8988](https://github.com/irie-people/irie/commit/c9c89886e50d80563cd39ac01eb620127047b4ff))
* **brand:** rename the command, folders and guide in a copy's texts ([d982d13](https://github.com/irie-people/irie/commit/d982d13b8a9f414dc068520359d7f13fc2c96399))
* **build:** leave mac/ out of go's ./... patterns ([519e285](https://github.com/irie-people/irie/commit/519e285a547b9dd223bc73fc6951ef48494bbc63))
* **chain:** keep the sidebar's chain in a folder of its own, beside the founding documents' ([546d655](https://github.com/irie-people/irie/commit/546d65565bbd1bd6f04f882cf866733d7415c516))
* **chat:** a mention is known by its channel as well as its ID ([98ff27c](https://github.com/irie-people/irie/commit/98ff27c59fbc4fe1dfecabd2a9b57a2b03d29b2a))
* **check:** say a share under its floor as under it, cut to a tenth ([826569a](https://github.com/irie-people/irie/commit/826569aca734a94791998f15c74e965e02ab029a))
* **check:** set coverage floors a point and a half under, and change none on a failed run ([4cda9ba](https://github.com/irie-people/irie/commit/4cda9ba82343aab31bef02e2971ec2beac9463c5))
* **cli:** end setup with the brand's tagline ([5cda371](https://github.com/irie-people/irie/commit/5cda371e31a44940e7591a08118aad17cd103248))
* **cli:** line the help up for a command of any length ([a5de737](https://github.com/irie-people/irie/commit/a5de737913719bddf3fb967344a3531e59e1dcd7))
* **config:** send a duration to the running core as text ([b7390a7](https://github.com/irie-people/irie/commit/b7390a7c44d09bdcbcf8d4a6910ce2ead3f3960f))
* **core:** add the founding op to the public wire types ([564ef86](https://github.com/irie-people/irie/commit/564ef86f06d50bc5d320be292287ca2197c14760))
* **core:** keep the list's order, spaces, groups and colours through a restart ([846c7cb](https://github.com/irie-people/irie/commit/846c7cb02b092cb63b18785e9ab6329363407634))
* **core:** leave a frozen card that rests to end at its SIGTERM ([2a66219](https://github.com/irie-people/irie/commit/2a66219c231b475d3dd7601becce9860a0edc278))
* **core:** list only the built plugins' commands for an unknown one ([ed1032a](https://github.com/irie-people/irie/commit/ed1032a69f305aa18e3ac05598cb0fffb263ee25))
* **core:** never rest a card whose work goes on in the background ([890c067](https://github.com/irie-people/irie/commit/890c0676570ed4200076e1a90c09b36c38e137cc))
* **core:** offer no card of a plugin the build leaves out ([1e3aecb](https://github.com/irie-people/irie/commit/1e3aecb1315df136f9f4fd950b4af30b2e735b69))
* **core:** only the person turns a plugin on ([ae8d25a](https://github.com/irie-people/irie/commit/ae8d25aa9397f9e5c8f89000618b714d349d6847))
* **core:** put the costs op's types on the wire ([4612f4b](https://github.com/irie-people/irie/commit/4612f4b2163435ae45bc9ec1b28624d1a4e20331))
* **core:** refuse keys from a caller in an agent's process tree ([872e766](https://github.com/irie-people/irie/commit/872e7666fbf20976d247994627e673da35e74a43))
* **core:** rest cards only once the memory warning has lasted 30 s ([986cc5e](https://github.com/irie-people/irie/commit/986cc5ef0f1256aabd1384254f243a8805eb2977))
* **core:** say a card rests to free memory, not how much ([08d9b33](https://github.com/irie-people/irie/commit/08d9b335f3cf12b342e48ef15067336f628fb34c))
* **core:** say once that find reads words alone while models are off here ([fa8a791](https://github.com/irie-people/irie/commit/fa8a7915658c4dd46b0db46bc73d493f42e5044a))
* **core:** stop Irie's own model servers once no session works on them while models are off here ([60332f1](https://github.com/irie-people/irie/commit/60332f1ecc0c2262cec093496c7b3aabd5eda40f))
* **core:** write the wire's new aliases as go generate does ([4c1b74e](https://github.com/irie-people/irie/commit/4c1b74e2660603de56e1fa759b42087d5a2b5057))
* **ctl:** send and continue take a session's name, as close and park do ([aca2799](https://github.com/irie-people/irie/commit/aca2799ae22be6d070d22930a221092b32af94f5))
* **designcheck:** list the browser extension's copy only where the plugin is built ([c8bfbb5](https://github.com/irie-people/irie/commit/c8bfbb5a7fa4d15de0303ff2dec4d9c9b3ebf368))
* **fallback:** wait for the agent's prompt before switching models at a limit ([6b9fbef](https://github.com/irie-people/irie/commit/6b9fbefcc14885905f415d6b88d1dca818a7210a))
* **find:** let the background read finish on a busy Mac ([0d5b2a4](https://github.com/irie-people/irie/commit/0d5b2a47f434c3915e358fc20553dc2a2a831661))
* **founding:** call the plugin Charters in the plugins test and the words around it ([bf0d09d](https://github.com/irie-people/irie/commit/bf0d09d1d530417578f837d1824c3a7d502ad076))
* **founding:** follow the parchments in four marks the transcription missed ([82f1c12](https://github.com/irie-people/irie/commit/82f1c120c9ec76a794222f5a21bfd55532cd6440))
* **founding:** generate the wire for the charters' links ([0ae5b2b](https://github.com/irie-people/irie/commit/0ae5b2b2600eb0c95b1c613874f7d76f1ef37a37))
* **founding:** keep the skill's description under the cap ([bde3d51](https://github.com/irie-people/irie/commit/bde3d51872434815d2ef1e4fd3e7e9fd5282301f))
* **founding:** name the product through the brand ([d2010b2](https://github.com/irie-people/irie/commit/d2010b2577dbe051d6986a456f7a07702c5dd473))
* **genui:** hold a local model's cards to their schema, and explain from what was said ([e9199fc](https://github.com/irie-people/irie/commit/e9199fc158744b8f36b353c6e9ff01f4b954037d))
* **genui:** read a small model's loose parts as meant, and keep cards normalised ([90b156b](https://github.com/irie-people/irie/commit/90b156b5d89bdfca4dc8cdc120798764023e1fd3))
* **jammin:** name the product through brand, and fixture files by their URIs ([c2333ce](https://github.com/irie-people/irie/commit/c2333ceffad5dfdbde39f35c6bbb0bfef21f4222))
* **journal:** recover from a failed write, and say when lines cannot be read ([405bdc2](https://github.com/irie-people/irie/commit/405bdc2a386e11c9aa98c03e6e525d5d7006f307))
* **learn:** generate the wire file for the Teach tile's explain feature ([3a8e5cc](https://github.com/irie-people/irie/commit/3a8e5cc937aa78a712cb549b50e87bf03b0b409a))
* **learn:** name the brand in the library's files and the tile's fixtures ([797e1f5](https://github.com/irie-people/irie/commit/797e1f585f2f9f1ec4216d7bd1e839d842d4ccc2))
* **ledger:** price fallbacks and refusals as they are billed ([762a9cb](https://github.com/irie-people/irie/commit/762a9cb1d8cd1714eaf713d0124004e41e794238))
* **lessons:** name Irie through brand in who stopped a call ([c754e6d](https://github.com/irie-people/irie/commit/c754e6dff3587792a73c9b5c5079cee5fb2fd2d1))
* **lessons:** wait on the disk floor sysload keeps for swap ([0e6a4c3](https://github.com/irie-people/irie/commit/0e6a4c3cb961491db1bb3271c3a62f0ab7d80fa6))
* **lid:** run the launchd agent through a launcher no install replaces ([9858ddb](https://github.com/irie-people/irie/commit/9858ddb36768aa31d9a55288e3e967056dd0196b))
* **local:** cap a local model's replies so a 64k session keeps room to work ([aafd894](https://github.com/irie-people/irie/commit/aafd894d5cccd6bd1d76ca0d1330525f8dce44d2))
* **local:** leave the user's auto memory out of a local model's sessions ([4f2c200](https://github.com/irie-people/irie/commit/4f2c200083ed3757ea44d25cffb1e9ec0f24331a))
* **local:** refuse subagents in a local model's sessions ([7a86975](https://github.com/irie-people/irie/commit/7a8697537b847f51bed70f3ea30a6e5fac2bf8a3))
* **mac:** give the soft button's capsule circular ends ([841bb53](https://github.com/irie-people/irie/commit/841bb531c0a92b25d446f5851bc3b2c1b477d83a))
* **mac:** keep the title bar's buttons in sight beside a long subtitle ([4ea9197](https://github.com/irie-people/irie/commit/4ea919703806452ba25b2dbcedc19da267b0b2af))
* **mac:** keep the title bar's counts and VPN shield out of its overflow menu ([1142ee8](https://github.com/irie-people/irie/commit/1142ee849a0d80c90988d31d0d1cf49cab4bde7c))
* **mac:** name the brand in the close question's snapshot branches ([ce50b41](https://github.com/irie-people/irie/commit/ce50b41dd856992bf7c10fd7a4a7bf8a2af7dd56))
* **mac:** name the brand in the Reading view's fixture picture ([840c34f](https://github.com/irie-people/irie/commit/840c34f9683782ba2db4b06885125f1f86bea23b))
* **mac:** read open's combined flags in irie away, so -na names its app ([e032f42](https://github.com/irie-people/irie/commit/e032f420b974c48c8fbbbcbf20700c0f45d5d951))
* **mac:** the Chat tab's count is a dot over its icon in a strip of icons ([689a7ff](https://github.com/irie-people/irie/commit/689a7fff242337bd53083875359655170a4c9a89))
* **mac:** unfold a sidebar that a relaunch brought back folded ([d067702](https://github.com/irie-people/irie/commit/d067702e6c39d693f21f5696c97298a42287bb9d))
* **materialize:** find the card model in localmodel, not the Terms plugin ([48021d2](https://github.com/irie-people/irie/commit/48021d2bd0d03effa49ce73c86a9656d7947fbda))
* **raphael:** empty a tool's cache only in a folder named as a cache ([732b34d](https://github.com/irie-people/irie/commit/732b34d744907347fc7e5b97a6ec8717a8c63904))
* **raphael:** name Raffi through the brand in the left-running findings ([9257e38](https://github.com/irie-people/irie/commit/9257e38f01ad16d70a33faf6f7118a167fcdf8f9))
* **raphael:** name Raffi through the brand in what he keeps and tells ([557d839](https://github.com/irie-people/irie/commit/557d839f5c6cfa95108a420dcb689cbeb885a8a5))
* **ready:** tell another program of the command's name from another build ([befc157](https://github.com/irie-people/irie/commit/befc1571a70cad215cc2b6540bbb9b97b614aeab))
* **remote:** wrap the phone's Term view to read upright, and mend its small faults ([c8c8b98](https://github.com/irie-people/irie/commit/c8c8b98511334d4c8b97294a2b8e4ecf29150bf9))
* **tools:** an install commits the coverage floors its checks raise ([aae84e8](https://github.com/irie-people/irie/commit/aae84e8ac69e44e7666f711e8599ec8e2d000ad7))
* **tools:** give test and build runs turns, and a floor on free disk ([307a1c9](https://github.com/irie-people/irie/commit/307a1c94dc611055a76ce830db42cb706a203e61))
* **tools:** name the copy when live.sh installs one that isn't running ([eccb8ca](https://github.com/irie-people/irie/commit/eccb8ca68df70f30b924213b6ce39f4ef22b9c2b))
* **zen:** load your zen before the first zen op ([4902301](https://github.com/irie-people/irie/commit/4902301559d234df3614f555dfcc1ce0612dbb39))
* **zen:** name the version format through brand ([53d5e24](https://github.com/irie-people/irie/commit/53d5e24ad21bdd526e1bb5c3390529d6f4de42a2))


### Performance Improvements

* **browser:** serve every session's browser from one shared server ([7b76341](https://github.com/irie-people/irie/commit/7b763411f4a957f09d4cfa7f83bf94f4297e622b))
* make terms', testrun's and learn's tables on first use ([c0ab4e7](https://github.com/irie-people/irie/commit/c0ab4e7f77c7eda8b1b560cf6dfd6e92b21a7b0e))

## [1.9.1](https://github.com/irie-people/irie/compare/v1.9.0...v1.9.1) (2026-11-16)


### Bug Fixes

* **core:** read a + word as a pick only where it names one ([ec92d76](https://github.com/irie-people/irie/commit/ec92d768386666ba0cb0dfe59286aab9d611e9f8))

## [1.9.0](https://github.com/irie-people/irie/compare/v1.8.0...v1.9.0) (2026-11-16)


### Features

* **mac:** set the sidebar's sections apart with space and hairlines, and join what belongs together ([8722606](https://github.com/irie-people/irie/commit/872260666d7abdc7ad8905de888f8e37eedaccdc))
* **mac:** zen keeps the session's own card and panes ([14f08bd](https://github.com/irie-people/irie/commit/14f08bd726030fdc9ec1fa8c3d1a86b8aa9ac516))
* **mac:** zen mode on Fn+Z, the session alone in a layout of its own ([a323437](https://github.com/irie-people/irie/commit/a323437d9ec5f3c72a9532475de0364905cba19b))
* **mac:** zen's card becomes a header bubble over the terminal ([61daaa3](https://github.com/irie-people/irie/commit/61daaa37bb805088b657477d4d57e703557dd098))
* **terms:** Terms in short, a plugin of its own with a Terms tab in Irie ([9a11932](https://github.com/irie-people/irie/commit/9a11932bfca14a38f522584f60a51a52154e6247))
* **undo:** ask before ⌘Z or ⇧⌘Z takes a step, naming it ([4b7db63](https://github.com/irie-people/irie/commit/4b7db63b8d2a5bc6d102ea6b645688df80756305))

## [1.8.0](https://github.com/irie-people/irie/compare/v1.7.0...v1.8.0) (2026-11-16)


### Features

* **core:** keep each agent's window at its own session's terminal size ([e96cbfc](https://github.com/irie-people/irie/commit/e96cbfc3281db4026e944b9aa10c1507bcab5728))
* **core:** say where a terminal's link opens, by ui.terminal_links ([0e112c6](https://github.com/irie-people/irie/commit/0e112c67877150133f7a190865a0687639803d7c))
* **extension:** Irie in your browser, with Terms in short as its first tool ([372019f](https://github.com/irie-people/irie/commit/372019fbeffa2a8ebf42f38df42dad2a1788742d))
* **extension:** irie terms serve, the panel as a page for Irie's own panes ([5c5959e](https://github.com/irie-people/irie/commit/5c5959e3f6be69039615e61ea1e18db7c6eb8c98))
* **mac:** open a terminal's links in the session's panes ([6003581](https://github.com/irie-people/irie/commit/600358169826e898cecae5629273981458d7b8e6))
* **mac:** show or hide each session's panes as it last had them ([1d92d43](https://github.com/irie-people/irie/commit/1d92d431e0129658e7bc6f9e85387c483242bdd7))
* **plugins:** Bitwarden fills the sign-ins of your panes ([2f5a223](https://github.com/irie-people/irie/commit/2f5a22389121fb87c169f879ed74bc40cb96a725))


### Bug Fixes

* **core:** mirror the helpers op in the core package, and name irie-agents by brand ([20163ce](https://github.com/irie-people/irie/commit/20163ce305217ab3a418944381fae5ece7091fbf))
* **core:** pick out an app or a script a link names, never open it ([e926487](https://github.com/irie-people/irie/commit/e9264876a117d6b049d9b7e5c01520b762e9249b))
* **extension:** harden the terms reader and the host after review ([a859ff9](https://github.com/irie-people/irie/commit/a859ff91f6835ac9db506cf44612701318dfe4fe))
* **mac:** ask tmux for links in the app's own terminals only ([6385cc0](https://github.com/irie-people/irie/commit/6385cc0f201fad111a8b3de96c0b13e2bfbecfdb))
* **mac:** make every ⌘-click on a link open it, and leave the wheel be ([508fc5e](https://github.com/irie-people/irie/commit/508fc5e8b3038b5e0edb96481dd16aa05e31bdd5))
* **mac:** wait for the terminal before telling the core its sizes ([0f49cfe](https://github.com/irie-people/irie/commit/0f49cfe52d3d13979e694ed1d04970bf3af7b98c))
* stop macOS's firewall asking about irie at every install and test ([0764881](https://github.com/irie-people/irie/commit/076488168e7b6586cb60acf75ab76178feaa741d))


### Performance Improvements

* **tests:** run every test in 83 s instead of 595 s, spread over the CPUs, and rerun only what changed ([0f52e2b](https://github.com/irie-people/irie/commit/0f52e2bf4884d29c0049fdff04c52894a5be5513))

## [1.7.0](https://github.com/irie-people/irie/compare/v1.6.0...v1.7.0) (2026-11-15)


### Features

* **design:** start a design library for every client ([9245b1f](https://github.com/irie-people/irie/commit/9245b1fa52ce1231ef089cd7d198dffd2dd2b2f3))
* **groups:** move a group to another space or a new one, by menu or drag ([3b2d76a](https://github.com/irie-people/irie/commit/3b2d76aba83dd054c1558333a5946edce4ff503c))
* **mac:** fn+tab steps through the spaces ([4c7601b](https://github.com/irie-people/irie/commit/4c7601ba07201d7a9ec316de3d9ca25ca797cf22))
* **mac:** land a drag anywhere in the session list, groups into groups too ([34ae482](https://github.com/irie-people/irie/commit/34ae482acdaf6da02e5eef030e744e3a189ad938))
* **mac:** panes go over the terminal past its narrowest, and focus picks the one on top ([b36025b](https://github.com/irie-people/irie/commit/b36025becf2d21c3cd928215e73cfdf2aa28d224))
* **mac:** View › Panes Over the Terminal, and the overlap in the design library ([94232f8](https://github.com/irie-people/irie/commit/94232f80c93ef57499ba5b722879da4a7d1fd2e5))
* **plugins:** give the Variorum tab a switch of its own, so a bundle can turn it off ([5eff329](https://github.com/irie-people/irie/commit/5eff329a7b96cad9d5c98860d639f1cb4cb860ae))
* **remote:** open plugin panes on the phone ([f417507](https://github.com/irie-people/irie/commit/f417507df320854e51d29d2c09d3bef65be00676))


### Bug Fixes

* **mac:** redraw a card pinned or parked while the window is open ([dc81f78](https://github.com/irie-people/irie/commit/dc81f78612a4b9a579a18cbba7b0af0d51f4f94a))
* **theme:** keep every state colour apart for colour-blind viewers ([0545b5b](https://github.com/irie-people/irie/commit/0545b5bbef1ea2bfe5db50fafba172eba3e86366))

## [1.6.0](https://github.com/irie-people/irie/compare/v1.5.0...v1.6.0) (2026-11-15)


### Features

* **bench:** close a judged bench's runs and judge ([49656a0](https://github.com/irie-people/irie/commit/49656a006aa9fd82e80db0db4d27287a5f11d8ab))
* **core:** drop a closed session's worktree once its work has landed ([39d0c43](https://github.com/irie-people/irie/commit/39d0c435e21cadf161b55a4322bfcb9958cc8d8a))
* **core:** lock each session's setup and check it against OSV.dev ([51cd323](https://github.com/irie-people/irie/commit/51cd323da144b653f00c625691250689186e5ff2))
* **core:** make freezing or thawing them all one step of the history ([5076366](https://github.com/irie-people/irie/commit/507636660ee663c3dbaf474510b3b8ec6b03b18a))
* **core:** mark each op inside or outside, and ask only where its effect leaves Irie ([2dafac4](https://github.com/irie-people/irie/commit/2dafac4c7e6b0ed47b545588e547ce65527ddb00))
* **core:** open a file beside the selected session with :open ([67e7a89](https://github.com/irie-people/irie/commit/67e7a89173ae077f05a139471f5702bf1f81e58d))
* **core:** open a file in a code card with irie ctl open ([03c8132](https://github.com/irie-people/irie/commit/03c81329c2742893e5bc8e6d7c8d9b4688cf7232))
* **core:** open a shell card beside a peer's session over ssh ([c72861f](https://github.com/irie-people/irie/commit/c72861fca6ba4764e6f52e2a77b8648743b2ba05))
* **mac:** calm the panes into one tab row and add a code card ([3680100](https://github.com/irie-people/irie/commit/3680100d111ade33e2fb19aa4df9bbbd53187325))
* **mac:** show the session's folder as a tree in a code card ([f8a959a](https://github.com/irie-people/irie/commit/f8a959ada543cedde916906c8b24f05010358d5c))
* **route:** sort tasks by labelled ones and hand slow delegations on ([78768d3](https://github.com/irie-people/irie/commit/78768d320a8ec525e54f7a1ac480b9a52aac5c3b))


### Bug Fixes

* **bench:** keep the profile in a peer run's playbook ([a4cbde3](https://github.com/irie-people/irie/commit/a4cbde37314f4d6502278d7ef634189bb95107b1))
* **bench:** refuse prompts no one will answer in a bench's sessions ([e0bb5f7](https://github.com/irie-people/irie/commit/e0bb5f71fa4f7fc571cbe786fbc8dc9e55f77abe))
* **bench:** show a bench given its id rather than bench the id ([2808cb8](https://github.com/irie-people/irie/commit/2808cb8751895584ce7b8ab22da02ee58e8f0ef1))
* **core:** keep a worktree that holds a checkout or a local file of its own ([f40bdea](https://github.com/irie-people/irie/commit/f40bdea0877152673e69b849ff66eddc167fb4de))
* **core:** name the product through internal/brand in a drop's word ([410e43d](https://github.com/irie-people/irie/commit/410e43db1fe2d79be1f8cd1c735fd4bd447db0b6))
* **core:** start a question that names no session as a task, and keep why a task was refused in view ([7a0508e](https://github.com/irie-people/irie/commit/7a0508e6cc392c5debeca7aab88e7d1750caa915))
* **jot:** start a jot that opens with “dont think” as a task of its own ([2eeac16](https://github.com/irie-people/irie/commit/2eeac160423773f27e9351cd299ba077737add4d))
* **live:** rebuild irie when the core package changed ([bb29203](https://github.com/irie-people/irie/commit/bb292036c8a1a1706e01e3d2b7802f63e67c4ecc))
* **mac:** keep a code card's typing safe and its editor on its file ([3e5ac7e](https://github.com/irie-people/irie/commit/3e5ac7e687a10053220371ab2bc104d606e6b10d))
* **mac:** keep the selected card, its lines and the terminal's frame on one session ([daae8f7](https://github.com/irie-people/irie/commit/daae8f780001668e5ad8b9e4de0c23f1f7a5de71))
* **route:** keep a handed-on subtask's name and show a wait run past as a least ([d57829a](https://github.com/irie-people/irie/commit/d57829a8d006a0cffc14749283b99a5bcb20958a))
* **route:** let the words' hard stand over the nearest labelled task ([11d86dd](https://github.com/irie-people/irie/commit/11d86dd08aa93917fbc56f2bcb45516cfc04fd81))
* **route:** regenerate the SDK's wire types and name the product through brand ([462ae08](https://github.com/irie-people/irie/commit/462ae080137b54ece8298f67ac3fb2351b36b25b))
* **theme:** tell needs from paused and done from frozen for colour-blind viewers ([378f197](https://github.com/irie-people/irie/commit/378f197ae9847c4a059fa6214ab6c9216a6ee8c7))

## [1.5.0](https://github.com/irie-people/irie/compare/v1.4.0...v1.5.0) (2026-11-15)


### Features

* **mac:** fold the panes down to a strip of their tabs ([5d09cfa](https://github.com/irie-people/irie/commit/5d09cfa934705fd5f566f5335ddecb7c3b0eeac0))
* **windows:** carry the core and the slot's terminal over one wsl.exe ([c9ff76b](https://github.com/irie-people/irie/commit/c9ff76b7641664b8eb98f79177cdc547e937f06f))
* **windows:** draw Irie in a window of its own on Windows ([34b05b2](https://github.com/irie-people/irie/commit/34b05b26e78722850ddeb56c55cb12e2a2de1aca))
* **windows:** install Irie for Windows and ship it in every release ([71959e7](https://github.com/irie-people/irie/commit/71959e7d577dff01bfc7204a221de2e8f3762b52))


### Bug Fixes

* **windows:** call WebView2 without go-webview2's generated binding ([5dfe0d0](https://github.com/irie-people/irie/commit/5dfe0d0b80d1cf2d1010dbc0443d7d2e67032a2e))
* **windows:** keep the page's first messages and COM's pointers safe ([aaf784e](https://github.com/irie-people/irie/commit/aaf784e99328b04cce3ca9244990b6db79c07edd))
* **windows:** name the product through internal/brand ([63361fc](https://github.com/irie-people/irie/commit/63361fcf4a14331ae1a41f58ea13426c55bc1ed2))

## [1.4.0](https://github.com/irie-people/irie/compare/v1.3.0...v1.4.0) (2026-11-15)


### Features

* **demo:** make a launch kit for each release ([532707a](https://github.com/irie-people/irie/commit/532707aac5ac1bd37b6d05c6b8c4ac5ce5aea2ad))


### Bug Fixes

* **plugins:** keep a broken manifest from hiding the plugins, and tighten panes ([deac4c4](https://github.com/irie-people/irie/commit/deac4c47aa1f404f417feea43e0d7b1cd7b031c9))

## [1.3.0](https://github.com/irie-people/irie/compare/v1.2.0...v1.3.0) (2026-11-15)


### Features

* **browser:** return a script's table as TOON to save the agent tokens ([e04152f](https://github.com/irie-people/irie/commit/e04152fcbad022bcdd601636c5d1668dd4af4b7b))
* **core:** keep held-back agents at full speed, and boost one after two API errors ([b5ff4bc](https://github.com/irie-people/irie/commit/b5ff4bc7eb54d6504d8baa228f12f38d4a7e0be6))
* **core:** meter prompt-cache rebuilds and weigh a cold wake's price ([8cbb64c](https://github.com/irie-people/irie/commit/8cbb64c49190e4e6ea4ff8f4b9ef133e01cdb4cc))
* **core:** run a shell of your own beside each session ([886626e](https://github.com/irie-people/irie/commit/886626ed67a6fd56c9c9eed748d15c316f7e50be))
* **core:** switch a session to its profile's fallback model at its model's own usage limit ([3ba71e5](https://github.com/irie-people/irie/commit/3ba71e550c0b0fbe696bd73922f6b103ddb48b24))
* let a boost change only the priority, never a card's place ([28b9620](https://github.com/irie-people/irie/commit/28b9620fb95bef7078c4c0fe5439f3862e24a672))
* **lid:** put the display to sleep when the lid closes during a hold ([0291d42](https://github.com/irie-people/irie/commit/0291d42d76b325402b88a9c9d447ebf12c3ec193))
* **mac:** offer lockdown and account time only for a VPN that has them ([8c14600](https://github.com/irie-people/irie/commit/8c1460039451612a2192e857ee64f9523930a475))
* **mac:** show Mail in the right sidebar and a window of its own ([67c31d1](https://github.com/irie-people/irie/commit/67c31d1d682ef9e3a2ccf4e5b2fec1ba0ceefa60))
* **mac:** show the note a writing session works on in a Variorum tab ([6f4934f](https://github.com/irie-people/irie/commit/6f4934f8cb81ace4de72d1dc9edba6986523b181))
* **mac:** show your own panes beside the terminal as a rolodex ([22827f7](https://github.com/irie-people/irie/commit/22827f793f21b20c8fb0702f26f08703443848f0))
* **plugins:** give :write sessions Variorum's door and add the variorum op ([b1d4db5](https://github.com/irie-people/irie/commit/b1d4db57ce2e71c60a9fa0149fcdda8064b3da40))
* **skills:** add the chaos monkey, /irie:chaos and +chaos ([3e47b40](https://github.com/irie-people/irie/commit/3e47b4016748d9c0f1fb852f943c4c407c9bf1ae))
* **vpn:** follow any VPN, and pin a company's copy to the one it approves ([bcf1573](https://github.com/irie-people/irie/commit/bcf15736141bde08ee8530cb92f4100d0869f707))


### Bug Fixes

* **core:** guard the boost's carry-on and the hook events a restart missed ([e583931](https://github.com/irie-people/irie/commit/e583931b7341924cea1107adc85134473a0a4d6a))
* **core:** leave a session without the model-switch hooks to wait for the reset ([c510fc7](https://github.com/irie-people/irie/commit/c510fc7c38e2aa44f5d4d3fa3499102616d3293d))
* **core:** name the dog's unproven claim in the generated wire ([90b6936](https://github.com/irie-people/irie/commit/90b6936d8e53a90c28726461f0d5e0837527112c))
* **core:** name the product through brand in the meter's cause words ([c13e1bc](https://github.com/irie-people/irie/commit/c13e1bc44eb568835b47733464218d2e04a95b05))
* **core:** price the conversation a session runs now, and tell long tool calls apart ([8ad4cba](https://github.com/irie-people/irie/commit/8ad4cbadd7ff8c97838fdfa05c26a52f9a80ffc8))
* **core:** start a pane's shell once and never leave it unowned ([34c0820](https://github.com/irie-people/irie/commit/34c08207b3d722cb3b81f3768ccd0985b4089098))
* **local:** cap the prompt cache and checkpoints of local model runners ([c46bbfa](https://github.com/irie-people/irie/commit/c46bbfa0d28d604ed235eae712b9a2a1ecf9f595))
* **local:** refuse a model on Ollama's MLX engine, whose memory Irie cannot cap ([d3ea809](https://github.com/irie-people/irie/commit/d3ea80961a2fe8fd2e926d6cbf697bd24c0ea54c))
* **mac:** bring the selected card into sight when the list is drawn afresh ([36cb99c](https://github.com/irie-people/irie/commit/36cb99c479b8b61fabcb875ff293932fd3ecd31f))
* **mac:** call the Mail parts' menu item Show Mail ([c999897](https://github.com/irie-people/irie/commit/c99989714e9274d1d09034996db9265afb104504))
* **mac:** keep the keyboard where you send it as the panes turn ([4b772c0](https://github.com/irie-people/irie/commit/4b772c0017c72fc0e9d088696426a8c76a7dd32b))
* **mac:** leave the live pane's marker out of drawn turns ([2af64b2](https://github.com/irie-people/irie/commit/2af64b25271f26dee79b282578078b5157ca7c1d))
* **mac:** name the right sidebar's tabs in its button's tooltip ([e7dd078](https://github.com/irie-people/irie/commit/e7dd078a0fe4573679484685cdefcbe8106fcb75))
* **mac:** remember the app's desktop when its window comes before launch ends ([01d2481](https://github.com/irie-people/irie/commit/01d2481a964ad14e20027093e3d178cc446a4cab))
* **mail:** sort by arrival and list folders on any server ([089a4e6](https://github.com/irie-people/irie/commit/089a4e69216eeb0251cd2b4f08bfc1b9e79ffff2))
* **provenance:** drop a row the union merge listed twice ([7a705b4](https://github.com/irie-people/irie/commit/7a705b4ed8e5d634acb856c7e16e5eff03ebee58))
* **skills:** match the variorum skill to Variorum's door ([2ff1ee4](https://github.com/irie-people/irie/commit/2ff1ee46ae3eb3dda7ea0e6034f88de634391ff4))
* **vpn:** keep addresses and prompts out of errors, and order reads ([d05525c](https://github.com/irie-people/irie/commit/d05525cf80dd598c506368cff504bff842967d5f))
* **vpn:** put --json before listen, so Mullvad's state comes through ([a0bc868](https://github.com/irie-people/irie/commit/a0bc8680da463406e1ad3073b48287843e2146b9))
* **vpn:** send the person to Cisco's app rather than open it ([b39927c](https://github.com/irie-people/irie/commit/b39927c1f138d762c725c35e56ef1a638c1de963))

## [1.2.0](https://github.com/irie-people/irie/compare/v1.1.0...v1.2.0) (2026-11-14)


### Features

* **arch:** let Gabriel boost your focus always ([0709aed](https://github.com/irie-people/irie/commit/0709aed5f3952e5b96e55ffcc2a92db0caed2cbd))
* **arch:** put the tab you are on first in Gabriel's focus ([46b473f](https://github.com/irie-people/irie/commit/46b473f232fb5435f8d4bc68e2c37405bee4ee86))
* **groups:** make a new group from a session's tab ([7625872](https://github.com/irie-people/irie/commit/76258726105be9b38cb4273757ec79b2f4bb7906))
* **groups:** put groups inside groups, and drag a group into another ([6816ee9](https://github.com/irie-people/irie/commit/6816ee9422aedf1d7727368e9331297b2ceafb51))
* **mac:** show the always boost in the menu, from the core's header ([62232b5](https://github.com/irie-people/irie/commit/62232b566260f1049feabc34da06a4e522f36107))
* **plugins:** add a markets plugin that shows your market map in a window ([08f733e](https://github.com/irie-people/irie/commit/08f733e3ebc9b6efad8ea55c76b67820494de043))
* **ui:** draw groups inside groups in the terminal sidebar ([4bf4d1d](https://github.com/irie-people/irie/commit/4bf4d1dc9599a7683d96188bd7feba8cd1265d33))


### Bug Fixes

* **arch:** keep the tab on top known whenever you are at the computer ([9d9e28b](https://github.com/irie-people/irie/commit/9d9e28b1c8bee7f7eaee718703daf3d348f7be42))
* **groups:** a drop in its own group moves a card there, and a renamed group's moves say its name ([bea1f1c](https://github.com/irie-people/irie/commit/bea1f1c65f40648440ee3ae7ef6b4f5357e9dd0d))
* **groups:** find a move's group in its space, and describe nesting ([c7e9f71](https://github.com/irie-people/irie/commit/c7e9f71fbf35b8c9286471349c7e76130a936411))
* **groups:** keep each group together, in place and in its space ([e5621cb](https://github.com/irie-people/irie/commit/e5621cbd5368c15e6c74ef4fa77a49417443be94))
* **groups:** keep the product's name out of the group examples ([0136b22](https://github.com/irie-people/irie/commit/0136b2280c1390d59e5dcc6870c25887f81498a8))
* **groups:** what review found in groups inside groups ([bac934c](https://github.com/irie-people/irie/commit/bac934c1ea10ef9d89b3ed4383307f261809cea9))
* **mac:** keep the Markets window's state on the main actor ([70610e5](https://github.com/irie-people/irie/commit/70610e5af587839b9e2797a38835c9d0a9e5cb07))
* **mac:** number each installed build so macOS reopens it, not an old copy ([2a03acb](https://github.com/irie-people/irie/commit/2a03acbfc565a3c9fdf52ecced35b85793e00fe7))
* **mac:** open a Markets link only at the person's click ([40b78ea](https://github.com/irie-people/irie/commit/40b78eace49e2bfc09f901d249876395cb52164f))

## [1.1.0](https://github.com/irie-people/irie/compare/v1.0.0...v1.1.0) (2026-11-14)


### Features

* **brand:** keep the product's names in one place ([8698483](https://github.com/irie-people/irie/commit/8698483ee742a77e8b66f4ab36238904dcc90f0a))
* **brand:** name the build tags a copy builds with ([698d654](https://github.com/irie-people/irie/commit/698d654318f229c1f8aa4e755fa8b08dfaaa8c41))
* **core:** bring back the sessions a restart lost ([24cf8ab](https://github.com/irie-people/irie/commit/24cf8ab0f29fc0a837c60b43f4eebdf1cef7752a))
* **plugins:** build Irie without a plugin's code ([a813f8c](https://github.com/irie-people/irie/commit/a813f8c74402ce44ce8dd438d49f1d7d6f5fbe2e))


### Bug Fixes

* **anon:** close three leaks found testing anonymous research ([60adf55](https://github.com/irie-people/irie/commit/60adf55b6c1654241ccfeff8a14bff4cf8d58bb1))
* **anon:** keep a quoted +anon task in its compartment ([726c120](https://github.com/irie-people/irie/commit/726c1201d593184e5fc0a929be41c089590280eb))
* **anon:** shut an anonymous session's shell in a sandbox ([c26dbed](https://github.com/irie-people/irie/commit/c26dbed438f4a8ca0bec305d9741d0ccbb70eeea))
* **mac:** give each build its own Brand.swift draft ([30b86d7](https://github.com/irie-people/irie/commit/30b86d72073cdfe45bd802b4cb045373556ae6ce))

## [1.0.0](https://github.com/irie-people/irie/compare/v0.2.0...v1.0.0) (2026-11-09)


### Features

* **anon:** research anonymously in compartments with exits of their own ([244f5b7](https://github.com/irie-people/irie/commit/244f5b750c42961903989f8fdf39d2b0e73b1f39))
* **browser:** agents drive Mullvad Browser through Irie's own MCP server ([49d1b30](https://github.com/irie-people/irie/commit/49d1b30510b8938791868915f24d6b16d1a49f02))
* **claude:** run sessions on the Agent SDK for credits that do not cover Claude Code ([c489b2e](https://github.com/irie-people/irie/commit/c489b2e7f8e5796917e7b91eb3a3fe2ce7c51f63))
* **context:** let old contexts go after context.keep_days, 30 by default ([5826794](https://github.com/irie-people/irie/commit/58267944c6fe5a5c8c379747a4e559dfe34348d6))
* **core:** a show brings its session into Gabriel's focus at once ([7375aaf](https://github.com/irie-people/irie/commit/7375aaf7006c50fb8c2d77304eb917ebbcfa25df))
* **core:** Claude Code's own panels in Irie's palette ([7e02412](https://github.com/irie-people/irie/commit/7e0241230b616935a92202330b7ecf7a65586444))
* **core:** every client draws in the Mac app's palette ([d0be490](https://github.com/irie-people/irie/commit/d0be4901ff25d450d2dfccbf8964532650b4b34a))
* **core:** make rename, reorder, freeze and promote undoable ([d03b8d1](https://github.com/irie-people/irie/commit/d03b8d1086f9a7ce35c381b6bd0d050ca569d1dd))
* **core:** pin sessions, close several as one undo step, and place new tabs ([806540c](https://github.com/irie-people/irie/commit/806540c316a51994da6dfe8e103d79d00157d301))
* **core:** spaces, named sets of sessions a sidebar shows one at a time ([f4ddaca](https://github.com/irie-people/irie/commit/f4ddacaccf0205a733e4343f19a7fd7a80918f1d))
* **core:** the theme op takes a palette of the user's own ([3e096c1](https://github.com/irie-people/irie/commit/3e096c1f940370e9f7a3b264e921352624877d15))
* **demo:** reels of a card that needs you, a closed window and a local model ([4b2feb9](https://github.com/irie-people/irie/commit/4b2feb9bf84d506d148059a625d687c987f1c1ca))
* hide a card's helper or teammate, or stop it ([2b7efb0](https://github.com/irie-people/irie/commit/2b7efb0ef0187f11b39445a650913861f27b6be3))
* **localmodel:** estimate sliding-window and looped models' cache ([def1b6f](https://github.com/irie-people/irie/commit/def1b6f079da8b352825878f16c01db14bfe71a3))
* **mac:** a Plugins menu in the menu bar ([ff1eedf](https://github.com/irie-people/irie/commit/ff1eedfa6bd9d87d9942969f7cca5cfa0c3e5a8e))
* **mac:** film answers, a closed window and steady frames in recordings ([6cd1b98](https://github.com/irie-people/irie/commit/6cd1b98c9e235742f5d5e9f4a4ca2de134dddce7))
* **mac:** make a theme, and save the window's layouts ([445c1c2](https://github.com/irie-people/irie/commit/445c1c24e807a451395e08a079968136d9abc162))
* **mac:** pick how long conversations are kept, in Settings ([1aa522f](https://github.com/irie-people/irie/commit/1aa522f43562d2ca5c4454c39c1ae59fa2f28a90))
* **mac:** pin, close several, pick cards, move keys and a Tabs settings pane ([f9f5611](https://github.com/irie-people/irie/commit/f9f5611ef72cb3c39f1e2197295dd3b3a3a1ff94))
* **mac:** show Irie's plugins in Settings, with each part's state and switch ([3f037f0](https://github.com/irie-people/irie/commit/3f037f0ea8773792b2d76cbbce97d29aac91a3eb))
* **mac:** show notices clear of the task bar, and keep them in a Notices tab ([6898153](https://github.com/irie-people/irie/commit/6898153b7a647f6bacb9129492b11be728120a9a))
* **mac:** slide the right sidebar in from the window's edge, as a drawer ([d8e08b7](https://github.com/irie-people/irie/commit/d8e08b70400de7ee46c6d6083528f0d36cceb6c0))
* **mac:** spaces as chips under the list, with keys and Move to Space ([670d66f](https://github.com/irie-people/irie/commit/670d66fe51b1c639d9e284a9b00086cbd7986a98))
* **mac:** the right sidebar sits inline after the terminal ([da5e3d4](https://github.com/irie-people/irie/commit/da5e3d487ab8fa4c63163464f60645442326562d))
* **park:** park moves a card into Parked at once, and unpark puts it last in the list ([2aadc37](https://github.com/irie-people/irie/commit/2aadc374fde55a6398b7abadfe18172308ad20c6))
* **peers:** put another machine's sessions in a group of their own ([cf8462c](https://github.com/irie-people/irie/commit/cf8462c48c93048dfbf39fddc62cc5f3b90c6e6d))
* **plugins:** a writing plugin, for writing in Variorum ([0caab9c](https://github.com/irie-people/irie/commit/0caab9cc0ea3aa06e8ffc33a3a2ff71cf79d47d5))
* **plugins:** plugins for Irie, starting with privacy ([4f7ab2a](https://github.com/irie-people/irie/commit/4f7ab2aa9100e75074a34ece74a886761a96cb50))
* **remote:** a Term view on the phone, with the terminal live ([c2ab7f2](https://github.com/irie-people/irie/commit/c2ab7f2323579f685c913a49f73be619f1e88b24))
* **site:** link-preview tags and a preview picture on every page ([1d12ffa](https://github.com/irie-people/irie/commit/1d12ffa999a7dd764ce479161523359137c96480))
* **trod:** keep the week to a day line with trod.pace ([df45141](https://github.com/irie-people/irie/commit/df451416e15deafacae9e7ddaed4446c79ed48d5))
* **write:** write with Variorum, Lillian Duarte's writing app, from any task bar ([5a0ec8f](https://github.com/irie-people/irie/commit/5a0ec8ff0d14f5659e45135ddd424f625de98256))


### Bug Fixes

* **anon:** turn anonymous research on before the optional installs ([088057e](https://github.com/irie-people/irie/commit/088057eab6459896489e85e5e704c5e9990b0297))
* **anon:** wait for Tor's ports to open before using them ([2267d50](https://github.com/irie-people/irie/commit/2267d5050a720b549d7a3337c7385dc44c0c8541))
* **arch:** Raphael gives a sidebar a minute before he restarts it ([370ea3c](https://github.com/irie-people/irie/commit/370ea3c03dbfadf5a0044f5aa3afbd63964b0357))
* **browser:** say 1 link listed, not 1 links ([671ac9d](https://github.com/irie-people/irie/commit/671ac9d8e4b35778f4662dc32b2bfead7efd6dd9))
* **claude:** run local models in accept-edits mode with build and test commands allowed ([f0a5dee](https://github.com/irie-people/irie/commit/f0a5dee0ca9a420e7b9913c37d097ed1f63eada1))
* **context:** a turn is one commit, its bookkeeping riding with the next ([83efc92](https://github.com/irie-people/irie/commit/83efc92f9f70f7891251d42d79ec84cba8b0ed58))
* **context:** pack the store and give its gc time to finish ([54f59cc](https://github.com/irie-people/irie/commit/54f59cc1db5b89467984e6fcb5a7be465afac655))
* **context:** store a turn as one commit, once its reply is written ([0f1096b](https://github.com/irie-people/irie/commit/0f1096bbcf885306ef1c19195689dde7432e5558))
* **core:** fit the waiting state round live's words, trod bot and lid ([f2d5637](https://github.com/irie-people/irie/commit/f2d5637da1b4bb613f97e86e9afce79caa11360e))
* **core:** round the agents' memory in the header up, not down ([42eef29](https://github.com/irie-people/irie/commit/42eef294598ad0d716821cb6ff535ef929c59971))
* **core:** stop the Iries that test runs and checks leave running ([3a4e220](https://github.com/irie-people/irie/commit/3a4e22060d109f97db7a6e2d04eae84d96eaa8c7))
* **core:** wait a minute for a new core to answer, not five seconds ([e34c0cf](https://github.com/irie-people/irie/commit/e34c0cf832e6861db9787f48c580ff1880b7515f))
* **demo:** delete a sandbox once its agents have finished writing ([e1f5e09](https://github.com/irie-people/irie/commit/e1f5e0960ed8a2555540f81c6863022d7f43bc43))
* **mac:** drag a program's panel edge in the terminal ([a3b53c9](https://github.com/irie-people/irie/commit/a3b53c937768fd9d968feb22031888691a91399c))
* **mac:** fill the join between the selected card and its terminal, over the divider ([7d6ea06](https://github.com/irie-people/irie/commit/7d6ea06e1e3bc5e6330d55d7e9f35a14a09782dd))
* **mac:** give the recording's window the store as the views now take it ([95d5245](https://github.com/irie-people/irie/commit/95d5245f42f1817bcb2c22e063f8885d87a916f4))
* **mac:** keep an arch item's buttons on the main actor ([f61b87e](https://github.com/irie-people/irie/commit/f61b87e2b00e57a6bda9cfcea64a5c0b5134a063))
* **mac:** resize the terminal once a drag of the sidebar ends ([7114385](https://github.com/irie-people/irie/commit/7114385718b2e180c516d2e17d7bdfd150f2ea21))
* **mac:** show a card in another space with one swap of the terminal ([1372b47](https://github.com/irie-people/irie/commit/1372b47ca163762b4e4329e8656490ae96ec623e))
* **raphael:** name each waiting update once, and an empty plist fairly ([f2606f4](https://github.com/irie-people/irie/commit/f2606f44c295f93482c1974a610d05863f22985f))
* **raphael:** take no sleep for a stuck core, and open the app again ([3e9779b](https://github.com/irie-people/irie/commit/3e9779b8edad5b54661dfa9b88a0ee5a2c254c03))
* **sdk:** keep escape sequences, controls and tabs in shown text out of the terminal ([4864b00](https://github.com/irie-people/irie/commit/4864b00bf3170c30f31b9994aef49a7842a6d794))
* **trod:** leave a peer's rows to its own core ([49c7483](https://github.com/irie-people/irie/commit/49c7483ccd9d5df096c2125e3a1681ec4568d8c2))
* **trod:** thaw one session at a time, and none into a signed-out agent ([fde80f3](https://github.com/irie-people/irie/commit/fde80f3995d42b578de16f3e25c7f0c9a5fdb880))


### Performance Improvements

* **mac:** a card's close items read the rows only once chosen ([722335c](https://github.com/irie-people/irie/commit/722335c1f6660ec8cd553339a9a4fc2973cbd4d8))


### Miscellaneous Chores

* release 1.0.0 ([cb1ecdb](https://github.com/irie-people/irie/commit/cb1ecdbe56979a02c28e0242fe41afab824e62cf))

## [0.2.0](https://github.com/irie-people/irie/compare/v0.1.0...v0.2.0) (2026-11-02)


### Features

* **arch:** every arch agent reports through the core, with a nickname and an icon ([71759a3](https://github.com/irie-people/irie/commit/71759a3637be814a9dd973100cb4d7dba929711e))
* **arch:** Gabriel gives the user's focus the machine first while it is busy ([a6cba59](https://github.com/irie-people/irie/commit/a6cba59e658980303cf8c0496d8c9ccd1f818bb5))
* **arch:** Gabriel keeps agents from taking your focus, and installs wait until you look away ([ca11ba9](https://github.com/irie-people/irie/commit/ca11ba909982ddd22a447510d17b34aedf2aa2aa))
* **arch:** Gabriel's boost puts your focus first at once, the safe overclock ([b6ca0b5](https://github.com/irie-people/irie/commit/b6ca0b5c87194e6db5a6a908caa05812dd5e161d))
* **arch:** Mikael, the first arch agent, stands with every session against evil ([819788e](https://github.com/irie-people/irie/commit/819788e257e1a03abc374b8d5b4fc19d4c77bcd1))
* **core:** a jot that reads as more for the one just sent goes to its agent ([0800284](https://github.com/irie-people/irie/commit/08002847c118d34591f844375e7842c5f1c84945))
* **core:** a pair op for clients that show a pairing code ([d26a49e](https://github.com/irie-people/irie/commit/d26a49ed9fbd82741eaff765f0a83a2a8c74ffcb))
* **core:** a peer's finished work comes back, and no peer's frame can stop the core ([e5262b0](https://github.com/irie-people/irie/commit/e5262b0231d3c1f50f94ff89dd0d1ef3c67362d3))
* **core:** a peer's row says where it runs, in every client ([aa603e0](https://github.com/irie-people/irie/commit/aa603e0ce7d1efa6b3ac027b1e0ec141a75ac5dc))
* **core:** a task typed to input is a jot, and input's apart takes one back ([2f14c08](https://github.com/irie-people/irie/commit/2f14c084759db0988c194d00ce011c893b2d081a))
* **core:** irie-core, one core that reads what a person types for every client ([126f2e3](https://github.com/irie-people/irie/commit/126f2e31d99d45afcd14edafc3fed144af194752))
* **core:** peers, another machine's sessions in the list and ^name to start one there ([10e4299](https://github.com/irie-people/irie/commit/10e42997fc0120902124e325260da6020f8f9b28))
* **core:** screen and keys ops for clients without a terminal ([111ef03](https://github.com/irie-people/irie/commit/111ef0347eefa2fbc071a934f9ce5e507046fd21))
* **core:** the balancer, and no task where the hooks differ ([87bce2b](https://github.com/irie-people/irie/commit/87bce2bcaa4fa59134e56284ab5a5adbc9664ca5))
* **core:** the header says how busy the machine is ([f25c4ef](https://github.com/irie-people/irie/commit/f25c4ef41da32cedc57e394d39fe0248a721b1b5))
* **filetx:** writes take the file's write lock and land in one rename ([b071a38](https://github.com/irie-people/irie/commit/b071a384821b7ddbb8f06180e37090bd24078399))
* **install:** one line installs Irie from each release's downloads ([ad52ee6](https://github.com/irie-people/irie/commit/ad52ee6f08d7a44e46a473ac92c3500516680e6e))
* **ios:** a native iPhone app ([6e4d5ec](https://github.com/irie-people/irie/commit/6e4d5ecb3dfa109bb801d5066080f4ddb8613eeb))
* **ios:** the VPN on each machine's card, with Connect and Disconnect ([2e85559](https://github.com/irie-people/irie/commit/2e85559431015bdaccdbcf4a8fcf23b804e863f7))
* **learn:** tutor mode, pictures and Irie tips for Claude Code sessions ([84b5116](https://github.com/irie-people/irie/commit/84b51167f6e762c6a46efb86a71b6598d6c63182))
* **live:** an install can also fast-forward a remote main, with irie.push ([611cdd1](https://github.com/irie-people/irie/commit/611cdd1fb9bb4e65a015175ab674a12b3fd73eda))
* **mac:** a drag selects in the terminal and copies when you let go ([6102bce](https://github.com/irie-people/irie/commit/6102bce7233a2fdc684bcc9eb390778bbea7c620))
* **mac:** a Learning tab, a Help menu with resources and a glossary, and diagrams ([812f854](https://github.com/irie-people/irie/commit/812f8548fb2d4046a31c8fa200befe38cd80a566))
* **mac:** Irie.app for Intel Macs too, in a release's universal app ([1310b0a](https://github.com/irie-people/irie/commit/1310b0a1cea0eb1c0c482dfe2a943d1cbd668df9))
* **mac:** Irie.app starts Irie itself and welcomes a first run ([1bd163c](https://github.com/irie-people/irie/commit/1bd163cbef88ad1f2da8a0f0affda5c8f950197a))
* **mac:** sign Irie.app with your own identity ([02ba684](https://github.com/irie-people/irie/commit/02ba684725df0cd29c9b591173fb887e9d38922d))
* **mac:** the task bar sends what is typed to the core, so every : command works ([e514df3](https://github.com/irie-people/irie/commit/e514df3517d1f5282f55ccb21854b410ef7719ae))
* **mac:** the task bar takes the next jot at once and offers New task ([155ed49](https://github.com/irie-people/irie/commit/155ed492581cd77fca24d513394cdc8b7b931c49))
* **peer:** irie peer list says whether each machine takes tasks, and why not ([ce9878b](https://github.com/irie-people/irie/commit/ce9878b0215d52707432f1c0f60c60dced639428))
* **remote:** a pairing link for a native iPhone app ([c7d93be](https://github.com/irie-people/irie/commit/c7d93bed944c7ca45bc0ba3e205fe838303f8031))
* **remote:** irie remote on and off ([d0ce282](https://github.com/irie-people/irie/commit/d0ce282398e7eae4f31b0db70ab4a315fb09e447))
* **remote:** log each setup step and each launch of the app ([64ef56c](https://github.com/irie-people/irie/commit/64ef56c2b03bf1ab3a79fd332f349a7dfa716a35))
* **remote:** notifications in the phone app, and polish ([fdcea11](https://github.com/irie-people/irie/commit/fdcea117e6ad8f129069ab8d2bfe066e34788f74))
* **remote:** notifications when a session needs you ([c66dd4a](https://github.com/irie-people/irie/commit/c66dd4a769e499fa9b224c3a9f7d3d1fcfef404d))
* **remote:** the phone app ([5a944c2](https://github.com/irie-people/irie/commit/5a944c2ed27190995b4e29b6089aa0ef053827b7))
* **remote:** the phone app's gateway, pairing and certificate authority ([a0779ff](https://github.com/irie-people/irie/commit/a0779ffe98dd04dbfa776e5e0e8fbf2dac599963))
* **setup:** irie setup and a first run that get a computer ready for Irie ([ef33a7b](https://github.com/irie-people/irie/commit/ef33a7b87393c7b2f197aa03af06c8cc11b80bf2))
* **skills:** a dead man's switch guide, the first of Irie's own skills ([0272b94](https://github.com/irie-people/irie/commit/0272b9453d44d6c72771b6e1f40a1b26403ed1e7))
* **skills:** hand each Claude Code session Irie's own skills as a plugin ([aa041dd](https://github.com/irie-people/irie/commit/aa041ddd109ad95f844dea28a633a1d5a4512584))
* **spawn:** your preferences, told to every session as it starts ([e66020e](https://github.com/irie-people/irie/commit/e66020eb17b208f2f82a43eec3dddb3bdd6d7f75))
* the freeze dog restarts Irie.app when it stops answering ([865d507](https://github.com/irie-people/irie/commit/865d507b00206abda887032b36fa8d4c8912ac49))
* **trod:** keep sessions going at night while you are away ([82a7cf8](https://github.com/irie-people/irie/commit/82a7cf828cb65e4fa319174f6c230d188dca5991))
* **trod:** start the trod bot by hand and see its boot print ([0a4c23d](https://github.com/irie-people/irie/commit/0a4c23df6691b8d2291935ce0a38329ea11f1851))
* **ui:** the terminal sidebar welcomes a first run with a task to try ([18ba5d8](https://github.com/irie-people/irie/commit/18ba5d84e2fb623f951cde027c13c42cb4442d72))
* **vpn:** Mullvad VPN in every task bar, the sidebars and the phone app ([2fb303b](https://github.com/irie-people/irie/commit/2fb303b93cec3be1053696ddbad34e8166747903))


### Bug Fixes

* calm agent colours, near opposite for cards side by side ([f9e03cc](https://github.com/irie-people/irie/commit/f9e03cc7954dfce8e0a47adf983c073dd76ce357))
* **core:** the public wire carries Gabriel's report ([7a776e2](https://github.com/irie-people/irie/commit/7a776e29ad646b49d7e4366bd94e4e2eb727b99b))
* **install:** no curl error before building from source ([cb82e71](https://github.com/irie-people/irie/commit/cb82e71af774c78b35f0b8a8ea24be8aee64e51d))
* **install:** sign a release's Irie.app with the identity build.sh uses ([3d11d93](https://github.com/irie-people/irie/commit/3d11d934e6ec2d83f58460c392061778ab9dc349))
* **ios:** the calm agent colours, and the colour the core gives ([b8e2327](https://github.com/irie-people/irie/commit/b8e23273810558eae5b0c5d1bebfcd293b677193))
* **live:** say when the install holding the lock is stopped ([412f15b](https://github.com/irie-people/irie/commit/412f15b5c7ba8f92ab29ace3a3ec29f8aa18d8aa))
* **mac:** read the setup session's reply with a type of its own ([c941874](https://github.com/irie-people/irie/commit/c9418744e626fbe567e4a60bf8e9a2e5d55b2668))
* **mac:** show a long preference or rule whole in Settings ([4aedb46](https://github.com/irie-people/irie/commit/4aedb46abd332ce5bb0cac9a538dad2be6cdd436))
* **mac:** the task bar's count of tasks starting no longer clashes with starting ([2aa2357](https://github.com/irie-people/irie/commit/2aa235727075d8c87634a87e5de558ea2caef2bd))
* **remote:** close what a review of the gateway found ([95ef8c7](https://github.com/irie-people/irie/commit/95ef8c770b6fff8a3617aa775441354609b92ffb))
* **remote:** code in link text, escaped backticks, and the app's cache ([9235848](https://github.com/irie-people/irie/commit/92358486477d14984a97ac5e9f9e607a011dada9))
* **remote:** no second first notification for a subscription the phone sent before ([95ef15f](https://github.com/irie-people/irie/commit/95ef15f24b1b56d409ccc7473c2f116027fd4118))
* **remote:** no Undo after a freeze, which the core can't undo ([ad7a063](https://github.com/irie-people/irie/commit/ad7a063ba7f0990690972ed990b6091f4282fe17))
* **remote:** the rest of the gateway review ([b66a865](https://github.com/irie-people/irie/commit/b66a865e27af7390382c84c487c5b922dc8ef0b6))
* **skills:** a guide runs in a folder of its own, trusted once ([7f59304](https://github.com/irie-people/irie/commit/7f593040c7f257db441d0f64c24d18c668aefa21))
* **skills:** the dead man's switch guide lists its contact card helper ([b23c999](https://github.com/irie-people/irie/commit/b23c99946cd30d5e386400d10df4a562216cdbcf))
* **test:** a killed or timed-out test run leaves no tmux servers behind ([90d30fc](https://github.com/irie-people/irie/commit/90d30fc718dede62d9f092eaad8c216d9fc03dd9))
* **vpn:** read the relay's name as mullvad-cli 2026.3 prints it ([13b838e](https://github.com/irie-people/irie/commit/13b838ecff194199647de7640038f6900905abe1))


### Performance Improvements

* **core:** the machine advert costs less while nothing changes ([235a62e](https://github.com/irie-people/irie/commit/235a62e929d6b7f704a1b9b99aa2bb4596e284b9))

## 0.1.0 (2026-10-31)


### Features

* a finished turn reads "to verify", and irie ctl close lets an agent close its own session ([ba4f211](https://github.com/irie-people/irie/commit/ba4f211c39c9fc545072ac961dea6644c07a01bb))
* a helper's work beside its session, as cards or as a terminal ([f56d838](https://github.com/irie-people/irie/commit/f56d838bbc329f3dcc6d33a802b4e6a6603bc865))
* a Settings window with every preference, saved to config.toml in place ([3d79c27](https://github.com/irie-people/irie/commit/3d79c2717b6d7eb70891e1dfb0f4e4c2714e3f46))
* a working session's state and its details take its agent's colour ([e5509c3](https://github.com/irie-people/irie/commit/e5509c3dc79467d41ffd0672299cc3a0f8bd6fd1))
* **core:** a jot dog sees each jot through until its work lands ([7feed9d](https://github.com/irie-people/irie/commit/7feed9dfd410c46a3c9bc6fefe7d189f95b66f00))
* **core:** close and reopen sessions ([8baafe7](https://github.com/irie-people/irie/commit/8baafe7708ada0872046968ab8d3cffa3926033d))
* **core:** freeze a whole tree at once, promote a session, keep one order ([7a9c18d](https://github.com/irie-people/irie/commit/7a9c18d9467e0feecb0a9a1a5a4d13a4eb3c92a6))
* **core:** send a message to an agent as a person typing would ([c909ae9](https://github.com/irie-people/irie/commit/c909ae94583f941d705130e821980da830280cd5))
* **core:** sessions get readable titles that follow Claude Code's own ([c874d47](https://github.com/irie-people/irie/commit/c874d47902f851aa3c89b27808a0bb283c12305d))
* **core:** spawn.close_when_done closes a finished session after close_delay ([7f8a25e](https://github.com/irie-people/irie/commit/7f8a25e0e9538536cbab78a428d3169a3c27ff58))
* **core:** undo and redo, asking when it is not sure ([9abaf32](https://github.com/irie-people/irie/commit/9abaf322c982ad2ba997bb02ec866c41cbee4ed1))
* **core:** undo takes back a park, and irie ctl parks and unparks ([d95cea0](https://github.com/irie-people/irie/commit/d95cea04f6681c949eacfe47c288225af02b108d))
* each row says in plain words what its agent is doing ([8b258c3](https://github.com/irie-people/irie/commit/8b258c34cb57dd03f5f90c32b118e864e5739cc0))
* **live:** an install must leave every agent's process as it was ([d45ab16](https://github.com/irie-people/irie/commit/d45ab167c54de58008c25ed38241f0a3c37c653c))
* **local:** +llama:&lt;model&gt; for one task, and name a model that fits now ([556244e](https://github.com/irie-people/irie/commit/556244e2c5ec189501390d45677eecfa70fef542))
* **local:** run big models on Irie's own llama-server, any llama.cpp build ([b50615d](https://github.com/irie-people/irie/commit/b50615de3a52c3b1640c65904f9ee7d628e62aa0))
* **local:** run the best quantized model that fits, and match names as Ollama does ([57ffba9](https://github.com/irie-people/irie/commit/57ffba99b2e6a26c6a70a2d5bcf99a4df4975650))
* **mac:** a file dropped on the conversation or the terminal goes into the agent's prompt ([ba5f13a](https://github.com/irie-people/irie/commit/ba5f13a5ae642bae3c1e672a0a0f1474d423e7f3))
* **mac:** a line ties the selected card to the terminal's frame ([6febb7b](https://github.com/irie-people/irie/commit/6febb7b290644209b854756be97e05b4ee5b8463))
* **mac:** a muted phrase bar under the terminal, cycling every 30 s ([deb35d7](https://github.com/irie-people/irie/commit/deb35d7a0c080da45e0e1d2a9f6fd92e54b17d66))
* **mac:** a new task starts behind the session on show, and unsent text survives a relaunch ([a6eb548](https://github.com/irie-people/irie/commit/a6eb548648a1c9d4270d8c090b4c2706603c7fe4))
* **mac:** a repo menu beside the task bar, and a new-task sheet on Cmd+N ([0a0dfde](https://github.com/irie-people/irie/commit/0a0dfdeff28b0216aa3da21f6966ec92553f8ba9))
* **mac:** a State | Repo switch, and the repo tree with helpers ([1facccf](https://github.com/irie-people/irie/commit/1facccf1f393cc7cf83a57eb2363b9ebfffea169))
* **mac:** a working agent takes its own colour, almost opposite the accent ([2ce59cf](https://github.com/irie-people/irie/commit/2ce59cf3875fd6441366fbb5e8d7bb484459ff40))
* **mac:** add Evergreen palette, soften the terminal focus edge ([aa88523](https://github.com/irie-people/irie/commit/aa8852301137296405cc5b428f147a98fbb9d6ac))
* **mac:** close sessions like tabs, and reopen them ([2b7e84a](https://github.com/irie-people/irie/commit/2b7e84ab0d736ca25b9b74954cb71cca63dc061b))
* **mac:** Ghostty draws the terminals, and its split keys work in the split ([2a030ea](https://github.com/irie-people/irie/commit/2a030ea5f2d00a03497d37f3db95a4194e4217c9))
* **mac:** give Irie.app its icon, drawn by tools/mkicon ([60d0cd0](https://github.com/irie-people/irie/commit/60d0cd075f2731c12a0a03a8f8cddf8c0e3c1749))
* **mac:** one row above the sessions instead of two ([0ad3bec](https://github.com/irie-people/irie/commit/0ad3beca1e8949af2d2a15ba28895f2dc9009cb1))
* **mac:** pause, resume and promote a session, and drag to reorder ([8826a2c](https://github.com/irie-people/irie/commit/8826a2ca2978ac4995f941a686600c3bcbc2be63))
* **mac:** review dock lists auto-closed sessions ready to review ([821f874](https://github.com/irie-people/irie/commit/821f8744de0cd42cbb2a7871856dfcdb3b49d878))
* **mac:** show the core version, muted, in the bottom right corner ([b9a47c5](https://github.com/irie-people/irie/commit/b9a47c5ed7648087dd5bce7167dee8253dbfd125))
* **mac:** the conversation view ([286dd3f](https://github.com/irie-people/irie/commit/286dd3fd35d53b47272911127aa79e32f79c5590))
* **mac:** the conversation view follows the palette and shows without a terminal ([aef6282](https://github.com/irie-people/irie/commit/aef62821a580ac48b73118f85e99a22b848e1fb6))
* **mac:** the details panel opens small, drags taller and minimizes to a line ([85802f1](https://github.com/irie-people/irie/commit/85802f167a2b1cf1dd39b6e1a84dd2dbffa36207))
* **mac:** the phrase bar cycles the owner's own phrases ([83d6dde](https://github.com/irie-people/irie/commit/83d6dde04d39d1a7813be688dd13f544f302b77f))
* **mac:** the sun and the name back in the title bar, beside the counts ([c38a8ec](https://github.com/irie-people/irie/commit/c38a8ecdcf36520612f73a23a22ea1ff02852c74))
* **mac:** three palettes, Rosewater by default, and DESIGN §5.3's marks ([4776cd5](https://github.com/irie-people/irie/commit/4776cd564d9f94c07543f23a97cb9492836ca29e))
* **mac:** up arrow in the task bar recalls earlier tasks ([1ca80e1](https://github.com/irie-people/irie/commit/1ca80e18205a4831c297cec0a32bb627ed113ce8))
* **mac:** up arrow in the task bar recalls earlier tasks ([f76dc40](https://github.com/irie-people/irie/commit/f76dc4050676c51266d56f75676a29a829e5d49a))
* **mac:** wash a working card in its agent's colour ([6fcd88b](https://github.com/irie-people/irie/commit/6fcd88b3dd50760bbef974e3b813c51381a0f78e))
* no Done group or count under close_when_done; ctl history and ctl reopen ([ea51eda](https://github.com/irie-people/irie/commit/ea51edad42bf23f8b7ca33ee2c2194e1dbbf77da))
* park sessions, in a list where only you move a card ([d7a2406](https://github.com/irie-people/irie/commit/d7a240661350998595fcb4559cf19fa3364c2e5a))
* parking puts a session out of sight and out of To verify ([daac737](https://github.com/irie-people/irie/commit/daac7374d7efea3afc02a9f7a0c34c1da35b5354))
* rename a session, and keep its name through restarts ([44c8973](https://github.com/irie-people/irie/commit/44c8973dca0968504ec050f34b4f8e8f6adb6b63))
* **statusline:** lead with the session's state and its helpers ([d7cba6c](https://github.com/irie-people/irie/commit/d7cba6c7bd9d8616c064ba40755822a5a11d55bc))
* teammates in terminals beside their session, as cmux splits them ([d30fbe0](https://github.com/irie-people/irie/commit/d30fbe0a22269c273642979d29b2ff919bad97eb))
* the conversation in the terminal slot, and a key to flip to the raw terminal ([0fc5a06](https://github.com/irie-people/irie/commit/0fc5a063e705c8f3f4436187ee66599b5b2e6f95))
* the Mac app draws done in red when ui.red_on_done is set ([c9544a4](https://github.com/irie-people/irie/commit/c9544a44aa482cd5a566898b815b47c6aaeb5db0))
* **ui:** cards, a repo tree and the mouse in the sidebar ([0a1b618](https://github.com/irie-people/irie/commit/0a1b61892e41a679c594f6315b34208cc922fbac))
* **ui:** hows X in the task bar shows that agent's status ([7e8195a](https://github.com/irie-people/irie/commit/7e8195a1740ba24568cb5c74763526bd28e6ab16))
* **ui:** Irie's palettes in the sidebar, and DESIGN §5.3 exactly ([88f9f07](https://github.com/irie-people/irie/commit/88f9f072e692c155112396982e3e6fed58821804))
* **ui:** u and U undo and redo, with the labels in the header ([694f71a](https://github.com/irie-people/irie/commit/694f71af5b8aa1a7414fa18dc03016a97d290876))
* **ui:** x x and :close close a session, and :reopen brings it back ([76613eb](https://github.com/irie-people/irie/commit/76613eb1e7058071c42fe500f5cae84ce3244e76))


### Bug Fixes

* **core:** a first core with the view starts on the session in the slot ([f32ddf6](https://github.com/irie-people/irie/commit/f32ddf6ecee6a9e6373c5f50fe962f7066641237))
* **core:** a session you close is done, and nothing brings it back ([187b72c](https://github.com/irie-people/irie/commit/187b72caa825bd908df3de355497123767749203))
* **core:** close_when_done leaves a session the user paused ([8fed164](https://github.com/irie-people/irie/commit/8fed1648261c4658820cf0a3d80c2b45c2ce4cbe))
* **core:** continue a frozen session before closing it ([5502fdd](https://github.com/irie-people/irie/commit/5502fdd3efbc00990f33330cf0af5123b068332b))
* **core:** keep a reopened session resumable before it shows life ([842048e](https://github.com/irie-people/irie/commit/842048ec2a73f009516e1ada10e78cf88f458216))
* **core:** never SIGKILL a pid that a closed host gave up ([0fd7e56](https://github.com/irie-people/irie/commit/0fd7e56efef77bdd54f6f053e01f8cf8fb070110))
* **live:** keep the core running when only Go tests changed ([6edab26](https://github.com/irie-people/irie/commit/6edab26ef5160e4a00a70b441eebc64759103ba8))
* **live:** the lock holds its install's pid, so a bare rmdir cannot take it ([3ce7455](https://github.com/irie-people/irie/commit/3ce7455df04522b7e91b031912d6e3b55fa854a6))
* **mac:** a card parked from under the pointer stays put, so a second click unparks it ([6ca5762](https://github.com/irie-people/irie/commit/6ca576271c5a206aa70fd56b54d2f0b4763811aa))
* **mac:** a selected card runs from the selection into its agent's colour ([852a56f](https://github.com/irie-people/irie/commit/852a56fae7afd10ddc5f0c2db93e832715afa2e8))
* **mac:** a selected working card keeps its agent's colour ([0f87e32](https://github.com/irie-people/irie/commit/0f87e321e0066de6f92ac563456125bc08e97b78))
* **mac:** bring back ⌘W, ⇧⌘W and ⇧⌘T ([d2e0b04](https://github.com/irie-people/irie/commit/d2e0b0424c303aec4e40accd71b626d93cdeb5ff))
* **mac:** Ctrl+Tab lands on the highlighted session ([3242a40](https://github.com/irie-people/irie/commit/3242a401e9d316879034e51d0396c44a6de7752e))
* **mac:** hold the hows notice open on the say() sleep ([aa64cf1](https://github.com/irie-people/irie/commit/aa64cf17effa935148299caccc2dc8bc9769055b))
* **mac:** Irie's sun and name back over the sidebar, above the find field ([9cf1e4f](https://github.com/irie-people/irie/commit/9cf1e4fb0c7b30649adc2c534e945c41051c9b96))
* **mac:** one inset for cards and fields, so their text lines up ([78479a0](https://github.com/irie-people/irie/commit/78479a022fdef63e8ff367fbf78f05f24997c42c))
* **mac:** show the session's name once in the right pane's header ([bb0b219](https://github.com/irie-people/irie/commit/bb0b219f197a09278b2c3dec38dad3a1d47926bc))
* **mac:** the details panel's buttons as icons, so they never get cut short ([d55fcca](https://github.com/irie-people/irie/commit/d55fccad06683b78f8a16c984b52103421e2caf3))
* **mac:** the right pane's title centres on the toolbar's midline ([0dc390a](https://github.com/irie-people/irie/commit/0dc390ad3e82de947948c292d74864c99c3e145f))
* **tools:** live.sh tells agents apart by pane and process, not by name ([7a76ddd](https://github.com/irie-people/irie/commit/7a76ddd949f342361c30dc8a2f310c94edd30ef4))


### Performance Improvements

* **mac:** SwiftTerm compiles once per release and compiler, shared by every worktree ([4c820ca](https://github.com/irie-people/irie/commit/4c820ca259ccf82959fe3139f952987e2c358fd2))
