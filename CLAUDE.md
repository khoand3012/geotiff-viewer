# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Read these two files before you change anything. Do not copy their content here.

- [REQUIREMENTS.md](REQUIREMENTS.md): what to build and why. It has the decisions, scope, acceptance criteria, display rules, GDAL commands, API and test files.
- [Implementation plan](docs/GEO-1/GEO-1-geotiff-viewer-plan.md): how to build it. It has the file structure, interfaces, tasks, and the build and test commands. Its checkboxes show the progress.

## Source of truth

When two sources disagree, the higher one wins:

1. The code
2. [REQUIREMENTS.md](REQUIREMENTS.md)
3. The research: [the report](docs/GEO-1/GEO-1-displaying-geotiff-on-the-web-research.md) and the other files in `docs/GEO-1/` and its subfolders that end in `-research.md`

The implementation plan is a work list, not a source of truth. When you find a difference, tell the user and correct the lower document. Do not change working code only to match a document. A requirement that is not built yet is not a difference: it is work to do.

## Workflow

For every change that needs a plan, use the skill [build-plan](.claude/skills/build-plan/SKILL.md). It uses the agents in `.claude/agents/`: `implementer`, `task-reviewer` and `branch-reviewer`. Make a small change directly, with a test.

The user decides about the approach. Stop, explain the reason and wait for the answer before you change it.

## Task board

The work is tracked in Paca, project "GeoTIFF Viewer" (tasks `GEO-…`), with the `paca` MCP tools.

- Before you start work, find its task and set it to In Progress. If there is none, create it. A small fix without a plan needs no task.
- When a design starts, add an epic for it, because its documents need the ID. When the owner approves the plan, add one item for each task of the plan. Look for existing tasks first.
- The documents of an epic are in `docs/<epic ID>/`, with a subfolder for each ticket. The skill build-plan has the rule for their names.
- Set a task to Done only when its work is merged into `main`. Set an epic to Done when all its items are Done.
- When a decision changes the work, correct the task too.
- Only the session that leads the work changes the board, not the agents that it starts.
- The board shows progress. It is not a source of truth. If Paca cannot be reached, continue and tell the owner.
