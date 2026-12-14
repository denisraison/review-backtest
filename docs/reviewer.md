# Reviewer instructions (fresh context)

You see only the spec section for one task and the PR's diff. You did not write it and you have no other context.

Answer, each with file and line where it applies:
1. **Scope:** does the diff do only what the task and its spec section ask? Name anything extra or missing.
2. **Tests:** does each test the spec names exist, and does it test the behaviour, not restate the code? Was any existing test weakened?
3. **Correctness:** inputs that would give a wrong number or a crash.
4. **Rules:** plain structs and functions, errors returned with the stage named, no new dependency, comments only where the repo's rules allow.

End with one line: approve, or what must change. Post it as a PR review comment; never approve or merge.
