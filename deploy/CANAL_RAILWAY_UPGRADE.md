# Maintained Railway deployment

The 2026-12-22 build integrates official v0.2.32 at 998890b2d8841464191cea06a297b27d39adb2f6. Previous production commit 52e1866c480577e7b7ad53412ebb0e1a92db8bc2 is the rollback target.

This build carries forward GPT HTTP cancellation and delivery accounting, observed-consumption safeguards against replay, request correlation, routing-capacity alerts, the 930-second Railway drain window, and managed non-root update protection. The OpenAI SSE scanner panic guard runs alongside delivery tracking. The Chat Completions fallback retains partial-failure classification, and usage recording retains the upstream platform quota context while keeping failed-response evidence out of the success counters.

Non-streaming OpenAI passthrough uses the actual outbound model while preserving first-output timing. Raw Chat Completions honors upstream idle timeouts while stopping GPT reads after downstream delivery failures. The video_read bridge defaults to off.

Docker, go.mod and CI use Go 1.27.5.

Migration 253 adds nullable groups.image_price_8k. Verify the prior migration ledger, existing configuration digests and the new column after cutover. Managed builds use the Railway drain window instead of the local upgrade supervisor.

The runtime is an immutable non-root container. The existing /app/data mount remains in use. Version checks stay available; direct binary updates and official-binary rollback remain blocked with DEPLOYMENT_MANAGED_UPDATE so they cannot overwrite maintained fixes.

## Upgrade procedure

1. Fetch a specific upstream release tag and merge it into this maintained branch. Resolve conflicts without discarding the GPT delivery/accounting patch.
2. Update `backend/cmd/server/VERSION` and the Dockerfile commit identifier. Review dependency and migration changes.
3. Run managed-update tests, GPT delivery/cancellation/usage regressions, upstream security regressions, frontend locale/type/build checks, and the backend build. Real model calls require a separate bounded budget.
4. Create and read back Railway snapshots for PostgreSQL, application data, and Redis; record the current successful deployment as the rollback target.
5. Verify the merged tree matches the tested tree. Pin the Railway production service to that merged commit and verify the staged change contains only the source commit SHA before applying it.
6. Wait for the exact new deployment to succeed. Verify `/health`, the public runtime version, managed update guidance, and unchanged account/key/configuration identities. Do not publish based only on upload success.
7. If acceptance fails, roll back to the previous successful **patched** Railway deployment. Do not point the service at the unpatched official image. Retain additive usage-log columns; no destructive database rollback is needed.

This maintenance release uses the existing CI and Security Scan workflows on the candidate commit before merging and pinning production. Existing workflow permissions are unchanged. Do not activate upstream release workflows or push upstream-shaped release tags just to ship this branch. Record acceptance for every maintenance release.

The Docker cache IDs are scoped to the existing Railway Sub2API service. Other installations must replace that prefix. No credentials or customer data belong in this repository.
