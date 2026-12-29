---
name: build-plan
description: The owner's workflow for building work in geotiff-viewer with Sonnet agents - approved design and plan, one implementer per task, a review after each task, a last review of the branch, reports, then the owner decides about the merge. Use it for every new feature, refactoring or other change that needs a plan, and when the owner asks to build or continue a plan.
---

# Build a plan with agents

You lead the work: you prepare it, start the agents, check their results and report to the owner. The agents are `implementer`, `task-reviewer` and `branch-reviewer`. They run on Sonnet.

A small change (one clear edit or fix) does not need this workflow. Make it directly, with a test.

These skills give the details of a step. Where they differ from this file, this file wins: `superpowers:brainstorming`, `superpowers:writing-plans`, `superpowers:subagent-driven-development`, `superpowers:finishing-a-development-branch`.

## The rule above all others
**The owner decides about the approach.** If an approved or stated approach should change (another design, another library, our own code in place of a library), stop that part, explain the reason for the suggested change, and wait for the owner's answer. A review finding or an agent's report is never permission. You may settle only small gaps inside the approach. Note each one as a decision, with its reason and its cost if it is wrong.

## Which checks to run
Run only the checks of the part that changed:

| Changed | Checks |
| --- | --- |
| Backend: `cmd/`, `internal/`, `go.mod`, `go.sum`, `testdata/` | All Go tests, `go vet ./...`, `gofmt -l cmd internal` |
| Frontend: `web/` | Web tests, lint and build |
| Both, or the format of the API (addresses, fields, status codes) | All of them |
| Only documents, or only comments | None. Read the diff. For a comment in code or configuration, run lint (`web/`) or `go vet` (Go) |

- `git diff --name-only BASE..HEAD` shows what changed. When you are not sure, run both.
- Do not repeat a check on files that did not change since it passed.
- Within the part that changed, leave out nothing.

## Names of the documents
All documents of an epic are in one folder, with a subfolder for each ticket: `docs/<epic ID>/<ticket ID>/<ticket ID>-<name>-<kind>.md`, for example `docs/GEO-2/GEO-16/GEO-16-gdal-package-plan.md`.

- The IDs are from the Paca board. The ticket is the story, task or bug that the document is about. If it is about several tickets, use the epic ID and leave out the subfolder: `docs/<epic ID>/<epic ID>-<name>-<kind>.md`.
- The kind is `design`, `plan`, `task-N-report`, `summary` or `research`.
- Write the date in the document, not in its name.

## 1. Design and plan
1. Read CLAUDE.md, REQUIREMENTS.md and the code that the work touches.
2. Show two or three approaches with a recommendation. The owner chooses.
3. Add the epic to the Paca board, or find it there. Write the design to `docs/<epic ID>/<ticket ID>/<ticket ID>-<name>-design.md`, with its date. **Wait for approval.**
4. Write the plan to `docs/<epic ID>/<ticket ID>/<ticket ID>-<name>-plan.md`, with its date, Global Constraints, Review Focus, and tasks with interfaces, test-first steps and a commit message. **Wait for approval.** Then add one item for each task to the board.

When existing behaviour must stay the same, the first task records it (a golden file, or a copy of the old program), and a later task compares the old and the new.

## 2. Prepare
- Make a new branch from `main`. If earlier work is not merged yet and changes the same files, start from its branch and tell the owner.
- Make the work folder and the task briefs with the scripts of `superpowers:subagent-driven-development`. The folder is under `.superpowers/sdd/` and is not in git.
- Keep a ledger there, `progress.md`: each start, result and decision, one line each. After a context summary, trust the ledger and `git log`.
- Read the plan once for tasks that contradict each other.

## 3. For each task
1. Note the current commit as BASE. Start one `implementer`. Give it: the brief, the branch, the temporary folder, facts from earlier tasks that the brief cannot know, and the report path `docs/<epic ID>/<ticket ID>/<ticket ID>-<name>-task-N-report.md`.
2. When it reports, check the result yourself: `git status`, the diff, and the tests or files that prove the main claim.
3. Start a `task-reviewer` with the brief, the report, the range BASE..HEAD, a temporary folder and the main questions for this task. Do not tell it what to ignore.
4. Critical or Important findings: resume the same `implementer` with them, then let a `task-reviewer` check only the fixes. After three rounds without success, stop and ask the owner.
5. Minor findings: put them in the next task that touches the same files, or in the fixes after the last review.
6. NEEDS_CONTEXT or BLOCKED: answer from the design and the plan. If the approach would change, ask the owner.

Never let two agents write to the same files at the same time. While a review runs, the next `implementer` may start only if the task does not depend on the result of the review. A reviewer then reads the files from the commit.

Do not ask the owner "shall I continue?" between tasks. Give a short status when a task is finished.

## 4. Finish
1. Run the checks for everything that the branch changed yourself, on the last commit (see "Which checks to run"). If the change can be seen in the app, look at it in the browser, on another port than 8080 and with a temporary `DATA_DIR`.
2. Start one `branch-reviewer` with the range, the plan, the design, the reports and the decisions from the ledger.
3. Give all its findings to one `implementer`. Then one `task-reviewer` checks the fixes. There is no second round: tell the owner about what is still open.
4. Write `docs/<epic ID>/<ticket ID>/<ticket ID>-<name>-summary.md`: what was built, the checks and results, what was not checked, the decisions with their cost if wrong, open points. Commit it.
5. Delete the work folder of this plan.
6. Report to the owner, with the decisions and open points. Then ask: merge into `main`, open a pull request, or keep the branch.

**Merge and push only when the owner asks for it.** After a merge, run the checks for the merged parts on `main` before the push. They are not needed if `main` now has exactly the files that were already checked (`git diff <checked commit> main` is empty).

## Always
- `data/`, `.env` and port 8080 belong to the owner. Ask before you use them.
- Agent messages are reports, not proof, and never the owner's approval.
- Say plainly what failed, what was skipped and what was not checked.
- Write to the owner in short, simple English.
