# Contributing

You need Go 1.27, Node 24 and Docker.

1. Run `make setup`.
2. Start `make run` and `make dashboard` in separate terminals. The default configuration uses local mock models and an in-memory ledger.
3. Make the change, with a regression test for anything that touches billing, authorization, routing or streaming.

Before opening a pull request, run:

```sh
gofmt -l cmd internal
make test test-race
make test-integration                # ledger changes, needs Docker
cd apps/dashboard && npx tsc --noEmit && npm test   # needs both servers
```

After editing `internal/storage/queries.sql`, run `make generate` and commit the result.

## Rules

- Keep sample data synthetic. Never commit credentials.
- Never log, trace or label metrics with prompts, outputs or upstream error text.
- Failure injection stays inside the isolated lab and must not reach network providers.
- Money is integer microdollars. Reserve before dispatch and settle once.
- Update `contracts/openapi.json` when a request or response changes.
- Publish only numbers you measured, together with the command and machine.
