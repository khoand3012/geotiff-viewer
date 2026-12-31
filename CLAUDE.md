# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Read these files before you change anything. Do not copy their content here.

- The designs in `docs/`: what was built and why, one folder for each epic. A file `*-design.md` has the decisions, the rules, the API and the known limits, and `*-summary.md` has the checks and the open points. Read [the base design](docs/GEO-1/GEO-1-geotiff-viewer-design.md) first: it has the scope, the rules for the pictures and the GDAL commands, the API and the test files. Then read the designs of the parts that you change.
- [README.md](README.md): how to build, start and test the app. Use only these commands.
- [Implementation plan](docs/GEO-1/GEO-1-geotiff-viewer-plan.md): how the first version was built. It has the file structure, interfaces and tasks. Its commands are for Windows and are out of date: do not use them.

The server runs only in Docker. Never start it with `go run`: it would open the owner's folder `data/`.

`data/`, `.env`, port 8080 and the Docker volumes `geotiff-viewer-data` and `geotiff-viewer-database` belong to the owner. Ask before you use them. For a test server, follow "A test server" in [build-plan](.claude/skills/build-plan/SKILL.md).

## Source of truth

When two sources disagree, the higher one wins:

1. The code
2. The designs in `docs/`, the files that end in `-design.md`. When two designs disagree, the newer one wins
3. The research: [the report](docs/GEO-1/GEO-1-displaying-geotiff-on-the-web-research.md) and the other files in `docs/GEO-1/` and its subfolders that end in `-research.md`

The implementation plan is a work list, not a source of truth. When you find a difference, tell the user and correct the lower document. Do not change working code only to match a document. A part of an approved design that is not built yet is not a difference: it is work to do.

## Workflow

For every change that needs a plan, use the skill [build-plan](.claude/skills/build-plan/SKILL.md). It uses the agents in `.claude/agents/`: `implementer`, `task-reviewer` and `branch-reviewer`. Make a small change directly, with a ticket and a test.

The user decides about the approach. Stop, explain the reason and wait for the answer before you change it.

## Task board

The work is tracked in Paca, project "GeoTIFF Viewer" (tickets `GEO-…`), with the `paca` MCP tools.

**Every change needs a ticket**, also a small fix and work that is added later. Only a question or a check that changes nothing needs none.

For a new idea of the user that needs a plan, in this order:

1. Create an epic. Its ID names the documents.
2. Write the design (the spec). Wait for approval, then update the epic to match it.
3. Propose a plan that defines the tickets: title, type, description and acceptance criteria. Wait for approval.
4. Create these tickets in Paca, under the epic. Only then start to build.
5. Set a ticket to In Progress when its work starts, and to Done when its work is merged into `main`. Set an epic to Done when all its tickets are Done.

Rules:

- **Small fix that needs no plan:** write no design and no plan, and create no epic. Create a ticket to log it, with a short description and acceptance criteria, then make the fix. Put it under the epic that it belongs to, or under none if no epic fits.
- **Additional work:** if the user asks for it, create a ticket before you start. If you or an agent found it, propose the ticket and wait. Put it under the epic that it belongs to, and set that epic back to In Progress if it was Done. If no epic fits and it is not a small fix, ask the user. A fix that a ticket needs to meet its own criteria belongs to that ticket.
- Look for an existing ticket before you create one. When a decision changes the work, correct the ticket too.
- The documents are in `docs/<epic ID>/`, with a subfolder for each ticket. The skill build-plan has the rule for their names.
- Only the session that leads the work changes the board, not the agents that it starts.
- The board shows progress. It is not a source of truth. If Paca cannot be reached, tell the user and ask before you continue.
