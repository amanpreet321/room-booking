---
name: plan-task
description: Plan one task from docs/TASKS.md before any code changes. Use when the user types /plan-task with a task number such as T05. Do not use it to write code.
---

# Plan one task

1. Find the task number in the request. If there is no number, use the first open task in `docs/TASKS.md`.
2. Read `AGENTS.md`, `docs/SYSTEM-DESIGN.md`, the task, and each acceptance test that the task names in `docs/SPEC.md`.
3. Make sure that the tasks before it are complete. If they are not, stop and tell the user.
4. Read the related code. Do not change files.
5. Write a plan with these sections:
   - **Goal:** one sentence.
   - **How it works now:** the files that you read, and their function.
   - **Files to change:** each file and the reason.
   - **Tests to write:** one line for each acceptance test.
   - **Risks:** data loss, permissions, two requests at the same time, and slow queries.
   - **Not in this task:** related work that you will not do.
   - **Questions:** items that the specification does not answer.
6. If you expect more than 300 changed lines, divide the task and show the parts.
7. Wait for approval. Do not write code.
