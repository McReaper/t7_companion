# Trigger evals

One case per directory: a prompt a real user might type, graded by which skill Claude invokes (`tool_used` on `Skill`). About a third are near-misses that must land on a *neighbouring* skill — that's what tests a boundary. Run from the repo root:

```sh
claude plugin eval plugin --ablation none --runs 1                      # the whole suite, once
claude plugin eval plugin --case scripting-zm-callback-never-fires --runs 1 --ablation none
```

Every run is a real model call billed to your plan. `--ablation none` skips the no-plugin baseline, which can't invoke plugin skills anyway. Results land in `plugin/evals/results/` (gitignored). When you change a skill's `description`, add or adjust a case here — see `plugin/skills/contribute/SKILL.md`.

Run a case whose skill competes with t7kb's own `search` (knowledge-base's above all) with `--allow-real-servers`. Without it the t7kb server isn't started, so the agent has no `search` tool and loads a skill for lack of one: the case passes where a real session would only search. The flag runs your installed t7kb as you, outside the sandbox.
