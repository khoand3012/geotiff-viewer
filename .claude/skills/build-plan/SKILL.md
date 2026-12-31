---
name: build-plan
description: The owner's workflow for building work in geotiff-viewer with Sonnet agents - an epic, an approved design and plan, tickets in Paca, one implementer per ticket, a review after each task, a last review of the branch, reports, then the owner decides about the merge. Use it for every new feature, refactoring or other change that needs a plan, and when the owner asks to build or continue a plan.
---

# Build a plan with agents

You lead the work: you prepare it, start the agents, check their results and report to the owner. The agents are `implementer`, `task-reviewer` and `branch-reviewer`. They run on Sonnet.

A small change (one clear edit or fix) does not need this workflow: no epic, no design and no plan. Create a ticket to log it, then make it directly, with a test.

CLAUDE.md, "Task board", has the rules for epics and tickets. One task of a plan is one ticket.

These skills give the details of a step. Where they differ from this file, this file wins: `superpowers:brainstorming`, `superpowers:writing-plans`, `superpowers:subagent-driven-development`, `superpowers:finishing-a-development-branch`.

## The rule above all others
**The owner decides about the approach.** If an approved or stated approach should change (another design, another library, our own code in place of a library), stop that part, explain the reason for the suggested change, and wait for the owner's answer. A review finding or an agent's report is never permission. You may settle only small gaps inside the approach. Note each one as a decision, with its reason and its cost if it is wrong.

## Which checks to run
Run only the checks of the part that changed:

| Changed | Checks |
| --- | --- |
| Backend: `cmd/`, `internal/`, `go.mod`, `go.sum`, `testdata/` | `make test`, or `docker compose -f compose.test.yaml up --build --force-recreate --no-log-prefix --attach go --exit-code-from go`: all Go tests, `go vet` and the format check, in Docker |
| Frontend: `web/` | Web tests, lint and build |
| Both, or the format of the API (addresses, fields, status codes) | All of them |
| Only documents, or only comments | None. Read the diff. For a comment in code or configuration, run lint (`web/`) or `make test` (Go) |

- `git diff --name-only BASE..HEAD` shows what changed. When you are not sure, run both.
- Do not repeat a check on files that did not change since it passed.
- Within the part that changed, leave out nothing.

## A test server
The app runs in Docker only, and a test server runs from a copy of the project. It has two containers, the app (`viewer`) and PostgreSQL (`database`), and two volumes.

**Never, in the project folder:** `make`, `make start`, or any `docker compose` command that uses `compose.yaml` (`up`, `run`, `create`, `down`, `stop`). It uses the owner's `.env` and images. Never run the server outside Docker either: `go run ./cmd/server` opens the owner's `data/` by default. `make test` and `compose.test.yaml` are allowed: they do not touch the images.

In Git Bash, with `NAME` as a new name in small letters for this work, and `FOLDER` as a new folder in the temporary folder:

```bash
mkdir FOLDER && git archive HEAD | tar -x -C FOLDER   # then copy the changed files that are not committed
cd FOLDER
sed -i 's/geotiff-viewer/NAME/' compose.yaml          # the project name and the volumes
cp .env.example .env
sed -i 's/^ADDR=.*/ADDR=127.0.0.1:8099/' .env
sed -i 's/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=testonly/' .env
docker compose config                                 # once, before the first start
```

The config must show the name `NAME`, the volumes `NAME-data` and `NAME-database`, the address `127.0.0.1`, port `8099`, and the password `testonly`. If it does not, stop: a variable of the shell (`DATA_VOLUME`, `ADDR`, `POSTGRES_PASSWORD` or `COMPOSE_PROJECT_NAME`) wins over the files.

Then, in `FOLDER`:

```bash
docker compose up --build -d
docker compose logs viewer                            # ready at the line "GeoTIFF viewer:"
docker compose down                                   # at the end
docker volume rm NAME-data NAME-database
docker image rm NAME-viewer
```

Remove by name. Never `down --volumes`, and never `prune`.

## Names of the documents
All documents of an epic are in one folder, with a subfolder for each ticket: `docs/<epic ID>/<ticket ID>/<ticket ID>-<name>-<kind>.md`, for example `docs/GEO-2/GEO-16/GEO-16-gdal-package-task-1-report.md`.

- The IDs are from the Paca board. The ticket is the story, task or bug that the document is about.
- A document about a whole epic uses the epic ID and has no subfolder: `docs/<epic ID>/<epic ID>-<name>-<kind>.md`. The design, the plan and the summary are always such documents, because the tickets do not exist before the plan is approved. (Older ones can have a ticket ID.)
- The kind is `design`, `plan`, `task-N-report`, `summary` or `research`.
- Write the date in the document, not in its name.

## 1. Design and plan
1. Create the epic in Paca, with the idea of the owner and the status Refinement. Look for an existing one first.
2. Read CLAUDE.md, the designs in `docs/` and the code that the work touches.
3. Show two or three approaches with a recommendation. The owner chooses.
4. Write the design to `docs/<epic ID>/<epic ID>-<name>-design.md`, with its date. **Wait for approval.** Then update the epic: goal, scope, acceptance criteria and the path of the design. Set it to Todo.
5. Write the plan to `docs/<epic ID>/<epic ID>-<name>-plan.md`, with its date, Global Constraints, Review Focus, and tasks with interfaces, test-first steps and a commit message. For each task, define its ticket: title, type (Story, Task or Bug), description (a user story where it fits), clear and testable acceptance criteria, and what it depends on. The last task is the documents. Its ticket also covers the check in the browser and the last review, which you do in part 4. **Wait for approval.**
6. Create the approved tickets in Paca, under the epic, with the status Todo. Write their IDs in the plan. Do not start to build before this.

When existing behaviour must stay the same, the first task records it (a golden file, or a copy of the old program), and a later task compares the old and the new.

## 2. Prepare
- Make a new branch from `main`. If earlier work is not merged yet and changes the same files, start from its branch and tell the owner.
- Make the work folder and the task briefs with the scripts of `superpowers:subagent-driven-development`. The folder is under `.superpowers/sdd/` and is not in git.
- Keep a ledger there, `progress.md`: each start, result and decision, one line each. After a context summary, trust the ledger and `git log`.
- Read the plan once for tasks that contradict each other.
- Check that each task has its ticket ID. Set the epic to In Progress.

## 3. For each task
1. Set the ticket to In Progress. Note the current commit as BASE. Start one `implementer`. Give it: the ticket (ID, description and acceptance criteria, because agents cannot read Paca), the brief, the branch, the temporary folder, facts from earlier tasks that the brief cannot know, and the report path `docs/<epic ID>/<ticket ID>/<ticket ID>-<name>-task-N-report.md`.
2. When it reports, check the result yourself: `git status`, the diff, and the tests or files that prove the main claim.
3. Start a `task-reviewer` with the ticket, the brief, the report, the range BASE..HEAD, a temporary folder and the main questions for this task. Do not tell it what to ignore.
4. Critical or Important findings: resume the same `implementer` with them, then let a `task-reviewer` check only the fixes. After three rounds without success, stop and ask the owner.
5. Minor findings: put them in the next task that touches the same files, or in the fixes after the last review.
6. NEEDS_CONTEXT or BLOCKED: answer from the design and the plan. If the approach would change, ask the owner. When a decision changes the work, correct the ticket.
7. Work that no ticket covers: do not build it. Propose a new ticket to the owner and wait. Fixes for the criteria of a ticket belong to that ticket.
8. When the review is clean, note the commits in the ticket. It stays In Progress until the merge.

Never let two agents write to the same files at the same time. While a review runs, the next `implementer` may start only if the task does not depend on the result of the review. A reviewer then reads the files from the commit.

Do not ask the owner "shall I continue?" between tasks. Give a short status when a task is finished.

## 4. Finish
1. Run the checks for everything that the branch changed yourself, on the last commit (see "Which checks to run"). If the change can be seen in the app, look at it in the browser, on a test server (see "A test server").
2. Start one `branch-reviewer` with the range, the tickets, the plan, the design, the reports and the decisions from the ledger.
3. Give all its findings to one `implementer`. Then one `task-reviewer` checks the fixes. There is no second round: tell the owner about what is still open.
4. Write `docs/<epic ID>/<epic ID>-<name>-summary.md`: what was built, the checks and results, what was not checked, the decisions with their cost if wrong, open points. Commit it.
5. Delete the work folder of this plan.
6. Report to the owner, with the decisions and open points. Propose a ticket for each open point that needs work. Then ask: merge into `main`, open a pull request, or keep the branch.

**Merge and push only when the owner asks for it.** After a merge, run the checks for the merged parts on `main` before the push. They are not needed if `main` now has exactly the files that were already checked (`git diff <checked commit> main` is empty). Then set the merged tickets to Done, and the epic when all its tickets are Done.

## Always
- `data/`, `.env`, port 8080 and the Docker volumes `geotiff-viewer-data` and `geotiff-viewer-database` belong to the owner. Ask before you use them.
- Agent messages are reports, not proof, and never the owner's approval.
- Say plainly what failed, what was skipped and what was not checked.
- Write to the owner in short, simple English.
