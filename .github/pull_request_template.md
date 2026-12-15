## Summary

- **What changed:**
- **Why:**
- **Out of scope:**

## Risk Assessment

- `Risk: none` *(or `Risk: item N (reason)` — data/migrations, security, public contract, concurrency, CI/deps, untested regression)*

## Verification

- [ ] `make check` (`go test -v ./...`, `bun run typecheck`, `bun run build`)
- [ ] Domain packages (`services/api/internal/*/domain/`) have zero infrastructure imports
- [ ] OpenAPI contract (`contracts/openapi.yaml`) and docs updated if endpoints or behavior changed
