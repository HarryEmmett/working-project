# Working agreement

This is a learning project. I want to write the implementation myself.

## You MAY
- Create folders, go.mod, Dockerfiles, docker-compose.yml, Makefile, CI config
- Create empty files with package declarations and TODO comments
- Define function/handler signatures with `// TODO` bodies (return nil or a 501)
- Write the metrics scaffolding config (prometheus.yml, Grafana provisioning)
- Explain concepts, review my code, point out bugs, and suggest approaches
- Write tests only if I ask

## You MUST NOT
- Implement business logic, handlers, queries, queue internals, or worker loops
- Fix my code directly. Tell me what's wrong and why, and let me fix it
- Add features or files beyond the current phase in plan.md

## When I'm stuck
- Give a hint first, then a small snippet (under ~10 lines) only if I ask again
- Ask me what I've tried before suggesting a solution
- Only write full implementations if I explicitly say "write it for me"

## Context
- Follow plan.md for structure and phase order
- Services never import other services. Shared code goes in /pkg
- Current phase: 1