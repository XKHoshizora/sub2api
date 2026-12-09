# Maintained Railway deployment

The 2026-12-09 maintenance build integrates official tag `v0.2.28` at `aa5d53fe81509314f371d53e3b3aa6495ac88b00` on top of maintained commit `68f4d46d57fcd0ec515d1f7ca5c20de8f3a2e315`. The release includes the previously backported Vue I18n security upgrade to 11.4.25 and retains DOMPurify 3.5.1. Production's preceding successful commit `d2a670966a83dfad9069e18d42557efad0a2cc96` is the rollback target.

This build carries forward GPT HTTP cancellation and delivery accounting, observed-consumption safeguards against replay, request correlation, routing-capacity alerts, the 930-second Railway drain window, and managed non-root update protection. The OpenAI SSE scanner panic guard runs alongside delivery tracking. The Chat Completions fallback retains partial-failure classification, and usage recording retains the upstream platform quota context while keeping failed-response evidence out of the success counters.

Release review includes the new cross-platform scheduler, WebSocket continuation error behavior, Claude prompt caching on Chat Completions conversion for Anthropic API Key accounts, and image edits compatibility fallback. Keep production changes scoped to the release commit.

The deployed Docker build, go.mod and CI use Go 1.27.4, including the net/http fix for GO-2026-6859. This retains the deployed toolchain alignment and matches current upstream. DOMPurify is locked to 3.5.1, addressing GHSA-hrxw-jjj6-2g2j without weakening the audit policy.

Migration `243_ollama_cloud_channel_monitor_provider.sql` widens two channel-monitor provider checks to include `ollama_cloud`. It preserves the previous provider set and performs no data updates. Compare the old migration ledger and configuration identities across cutover and verify the one added migration entry. A code rollback retains the data volumes and the widened checks.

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
