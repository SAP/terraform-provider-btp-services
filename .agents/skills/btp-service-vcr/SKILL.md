---
name: btp-service-vcr
description: Add or extend backend acceptance tests and sanitized go-vcr fixtures for a BTP service in terraform-provider-btp-services. Use for service recording helpers, credential obfuscation, targeted recording, credential-free replay, and diagnosing missing or misleading fixture coverage.
---

# Record and replay service acceptance tests

This skill complements, and does not replace, `provider-test-patterns` and `run-acceptance-tests`. Apply `provider-resources`, `provider-actions`, or `provider-ephemeral-resources` for the behavior under test, and the relevant Go testing skills. If a needed skill is unavailable, disclose that and consult authoritative testing documentation.

Do not assume missing facts. Inspect the tests, API contract, and recording setup; ask the user if backend selection, disposable prerequisites, environment-variable names, redaction requirements, or expected behavior is unclear. Continue independent local work while waiting. New tests target Terraform 1.15+ and must use the actual feature requirements of the pinned libraries.

Repository file paths are relative to the repository root; Markdown links are relative to this skill file.

## Inspect the existing test harness

Read these files before extending the harness:

- `btpservices/provider/cicd/jobs/resource_job_test.go`: Terraform lifecycle steps backed by recorded HTTP interactions.
- `btpservices/provider/cicd/utils/util.go`: service credential map, `SetupVCR` wrapper, `HCLProviderBlock`, and protocol v6 factories using `NewWithClients`.
- `btpservices/provider/tfutils/vcr.go` and `vcr_options.go`: shared recorder, modes, matching, and redaction extension points.
- `btpservices/provider/ctms/testutils/vcr.go` and `landscape.go`: explicit recording, body matching, service normalizers, fresh facades, and test-owned prerequisite cleanup.

The tests need a real backend to create recordings. Replays need the Terraform CLI, provider test harness, and committed fixtures, but no live service credentials. Existing `IsUnitTest: true` bypasses the testing library's `TF_ACC` gate; it does **not** make recording backend-free. Likewise, `TF_ACC=1` does not select recording mode.

## Add service support once

1. Keep tests beside their entities as `*_test.go`, and fixtures in `btpservices/provider/<service>/fixtures/`. Use a distinct cassette for each independent scenario; never share a writable recorder between parallel tests.
2. Reuse `tfutils.SetupVCRWithOptions` through the service's existing helper. For a new service, put a thin helper in service `utils` as CI/CD does, or `testutils` as CTMS does if production utility imports would create a cycle. Define only verified environment mappings and safe placeholders; prefer reserved example hostnames over real tenant hosts.
3. For new services, use `RequireExplicitRecording: true`. A missing cassette then skips unless `TEST_FORCE_REC=true`; report this as missing coverage. Preserve old services' recording semantics. The default `SetupVCR` is record-once, so a missing cassette there can require live credentials even when `TEST_FORCE_REC=false`.
4. Inject `rec.GetDefaultClient()` into the service facade, place it in `shared.ProviderClients`, and serve `provider.NewWithClients` through protocol v6 factories. OAuth requests still flow through the recorder. Use fresh client state where needed to exercise import/token behavior honestly. Do not let any tested request escape to a default network client.
5. Stop/save the recorder after all lifecycle and prerequisite cleanup requests. When all cleanup is synchronous, register `defer tfutils.StopQuietly(rec)` immediately after recorder creation, before `resource.Test`, so shutdown also runs on early fatal exits. If prerequisite cleanup uses `t.Cleanup`, register recorder shutdown with `t.Cleanup` immediately after recorder creation and before prerequisite cleanup callbacks. Cleanup callbacks run in reverse registration order, while deferred calls run before them.

## Match and redact without masking bugs

- Select matching from the wire contract: HTTP method and normalized URL, plus request body and relevant non-secret headers when needed to distinguish updates or concurrency behavior. Keep ordering, IDs, pagination, parent relationships, and status codes meaningful after redaction.
- Audit both request and response URLs, queries, headers, bodies, parsed forms, cookies, and transport metadata. Cover OAuth credentials/tokens and secrets in the selected service's payloads, including nested, encoded, or non-JSON content when present. Test the sanitizer with synthetic secrets before live recording.
- Prefer service-specific `VCROptions.Redaction` callbacks over changing global defaults. **A custom redaction policy replaces the default policy**; it must handle the new service's OAuth and payload secrets itself. Existing JSON string normalizers do not establish coverage for arbitrary binary, form, or numeric secret fields.
- The custom normalized hook keeps only `Content-Type` in response headers. If the API needs `Location` or `ETag`, preserve and sanitize those through the smallest compatible shared extension and regression checks; otherwise replay can conceal broken create/import/concurrency behavior. Request `MatchHeaders` does not preserve response headers.
- Do not strip meaningful fields just to make replay match. Do not hand-author a cassette from guessed responses or change a fixture to satisfy a failing implementation. Record actual backend behavior, then inspect sanitized output before committing. Never print live credentials while checking their presence.

## Cover behavior, then record narrowly

Use meaningful Terraform assertions for supported create/read/update/delete, ID/identity import, disappearance, singular not-found, plural empty/populated results, list identities and included state, and applicable action/ephemeral lifecycles. Cover realistic failure paths and secret persistence constraints where relevant. Follow `provider-test-patterns` for modern state/plan checks; older CI/CD assertions are examples, not a reason to avoid current features. Do not put trivial constructor tests in this suite.

Create and clean up test-owned prerequisites, or use explicitly documented externally managed ones. Do not assume a repository ID, destination, credential, or parent from another service's cassette exists in this backend. Parallelize only scenarios that cannot alter each other's objects.

Before executing, establish the selected backend, required credentials, and whether the requested live operations are authorized. Existing authorization carries forward; ask only for unresolved access or mutation scope. Missing access does not block writing tests and sanitizers, but real recordings remain pending.

After resolving placeholders, use a targeted command shaped like:

```sh
TEST_FORCE_REC=true go test ./btpservices/provider/<service>/<entity> -run '^<SelectedTest>$' -count=1 -v -timeout=20m
```

Do not force-record the whole repository or overwrite another service's fixtures. Once sanitized fixtures exist, run the same tests with `TEST_FORCE_REC=false`, `-count=1`, and the service credential variables unset in the test process. Check logs for replay, nonzero executed scenarios, and absence of skips; a green exit alone is insufficient. Make sure all interactions, including cleanup, replay and that fixtures remain unchanged.

If shared VCR behavior changed, replay affected existing service fixtures too. Hand fixture paths to [btp-service-integration](../btp-service-integration/SKILL.md) for drift detection. Report separately: tests written, sanitizer verified, real recording completed, sanitized fixtures inspected, and credential-free replay passed. Never describe mocked or skipped tests as recorded coverage.
