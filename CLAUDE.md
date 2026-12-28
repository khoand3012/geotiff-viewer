# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Read these two files before you change anything. Do not copy their content here.

- [REQUIREMENTS.md](REQUIREMENTS.md): what to build and why. It has the decisions, scope, acceptance criteria, display rules, GDAL commands, API and test files.
- [Implementation plan](docs/superpowers/plans/2026-12-25-geotiff-viewer.md): how to build it. It has the file structure, interfaces, tasks, and the build and test commands. Its checkboxes show the progress.

## Source of truth

When two sources disagree, the higher one wins:

1. The code
2. [REQUIREMENTS.md](REQUIREMENTS.md)
3. The research: [the report](docs/research/displaying-geotiff-on-the-web.md) and the notes in `docs/research/notes/`

The implementation plan is a work list, not a source of truth. When you find a difference, tell the user and correct the lower document. Do not change working code only to match a document. A requirement that is not built yet is not a difference: it is work to do.

## Workflow

For every change that needs a plan, use the skill [build-plan](.claude/skills/build-plan/SKILL.md). It uses the agents in `.claude/agents/`: `implementer`, `task-reviewer` and `branch-reviewer`. Make a small change directly, with a test.

The user decides about the approach. Stop, explain the reason and wait for the answer before you change it.
