# Agent instructions

- Read `README.md`, then the spec in `docs/specs/` for what you are touching.
- Intent and check first: every spec says what the result must achieve and how it is checked from outside the model (a hand-labelled answer key, real repos). Never edit a check to make work pass.
- Code computes every number. A model may only score or explain, and a check confirms its numbers against computed facts.
- Data in, data out: fetching, scoring, judging outcomes and reporting are separate stages passing plain files.
- Fixtures and committed data come from public repos only. No customer or employer data is ever committed.
- The answer keys and the notes about them live in a separate private repo that agents never see. Do not look for them, ask for them, or recreate them; the gates are run by the maintainer.
- Use existing tools before building anything: GitHub (PRs, Actions, CODEOWNERS), devvm for sandboxes, Paseo for running agents, open standards for formats. Build only what nobody has, and say what was checked first.
- Safe by default: least access for every token and job, secrets never logged, written or put in a URL, untrusted text (PR titles, bodies, API responses) never run as a command or path, third-party code pinned, and no protection bypassed by anyone.
