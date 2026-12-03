---
name: btp-service-entities
description: Implement and register one service-specific Terraform entity family in terraform-provider-btp-services, including resources, singular/plural data sources, list resources, applicable actions or ephemeral resources, service configuration, and meaningful backend-free tests.
---

# Implement and wire Terraform entities

This skill complements, and does not replace, `provider-resources`, `provider-configuration`, and `provider-test-patterns`. Apply `provider-actions` or `provider-ephemeral-resources` when relevant, `provider-docs` for schema documentation, and the applicable Go skills. Use `terraform-search-import` for discovery/import usage where appropriate. If a needed skill is missing, disclose it and consult authoritative Framework documentation; do not improvise Framework APIs.

Do not assume missing facts. Read the verified API contract and current implementation; ask the user if entity scope, lifecycle, identifiers, import behavior, secret handling, or configuration is unclear. Continue independent work while waiting. Target Terraform 1.15+ for new contributions, checking the pinned Framework/testing APIs and version requirements for newer features.

Repository file paths are relative to the repository root; Markdown links are relative to this skill file.

## Keep the entity increment small

Deliver one resource and its directly related data sources, discovery, and operations per implementation/PR. Use the same service name as `internal/<service>`. Each entity family has a folder in `btpservices/provider/<service>/`, as `cicd/jobs` and `cicd/repositories` do. Closely related child entities may share that folder, but unrelated resources belong in later increments.

Follow the CI/CD file responsibilities:

| File | Responsibility |
| --- | --- |
| `resource_<entity>.go` | Constructor, interface assertions, metadata/schema, configure, CRUD, identity and import |
| `datasource_<entity>.go` | Read one object using documented selectors |
| `datasource_<entities>.go` | Read a collection with its own collection schema/model |
| `list_resource_<entity>.go` | Terraform discovery stream and identity/resource results |
| `action_<operation>.go` | An imperative operation supported by the API |
| `ephemeral_<entity>.go` | Proposed local naming for Open/Renew/Close behavior; no current repository example |
| `types.go` | Terraform models and API-to-state/state-to-request mapping helpers |

Use focused extra type/mapping files if needed, as CTMS nodes do. Share service helpers in `<service>/utils` and cross-service Terraform helpers in `tfutils`. Keep API models in `internal/<service>/models`; do not mix API JSON structs with Terraform `types.*` state models.

## Implement the appropriate Terraform surfaces

Read `btpservices/provider/cicd/jobs/resource_job.go`, `types.go`, `datasource_job.go`, `datasource_jobs.go`, and `list_resource_job.go` together. For actions read `action_run_build.go` in the same folder. CTMS node/route implementations illustrate scoped identities and stricter configuration validation.

- Keep handlers thin: decode plan/config/state, validate diagnostics, map to API request, call the concrete facade, map the result, write state/identity. Reuse mapping functions when the semantics match. Preserve distinctions among null, unknown, empty, and API defaults; use existing Framework validators and plan modifiers rather than duplicating them.
- Implement singular and plural data sources separately when supported. A singular lookup must define missing/ambiguous-result behavior; an empty collection is a valid result. Do not emulate an undocumented lookup or list API. Explain an unsupported surface with API evidence and ask when the intended behavior is unclear.
- A list resource complements the plural data source; it emits identities usable by the corresponding managed resource's import. Honor filters, pagination, `IncludeResource`, cancellation, and a consumer stopping the stream. Append identity/state-setting diagnostics. Use the same resource mapper for included state where possible.
- Derive stable identity/import fields from the API and its parent/tenant scope, not just a convenient display name. Keep identity consistent across Create, Read, Update, List, and import. Support ID and identity import where applicable. Secrets unavailable on Read may make import unsupported; document the actual limitation rather than inventing state.
- Remove managed state only on a confirmed resource-not-found result; missing data source objects produce diagnostics, and an already-absent Delete succeeds. Authentication, permissions, transport failures, and unrelated 404s must not remove state.
- Use actions for actual imperative operations and ephemeral resources for transient values/lifecycles that must not persist. Evaluate write-only inputs for secrets when supported. Do not add these entity kinds just because they are available.

## Wire the service completely

For an existing service, extend its current registrations. For a new service, follow all these connections:

1. Add the client field (and identity scope only if needed) to `internal/shared/provider_clients.go` without replacing existing fields.
2. Create `btpservices/provider/<service>_config.go` patterned after `cicd_config.go` and the validation in `ctms_config.go`. Define the service model, optional nested block, descriptions, and configure function. Use verified `BTP_<SERVICE>_*` names; explicit known config wins over environment values. Diagnose unknown required values rather than silently falling back. Mark secrets sensitive, validate required values/HTTPS URLs/timeout, and use `buildUserAgent`.
3. In `btpservices/provider/provider.go`, add the model pointer, schema block, and conditional configure call. An absent block leaves that client unset and must not demand credentials. An explicitly empty block enables environment configuration. Each provider alias gets an independent client; configure should not mutate other services or authenticate them unnecessarily.
4. Add `<service>/service_package.go` with `Resources`, `DataSources`, `ListResources`, and `Actions`, returning no constructors for unsupported kinds. Append its `ServicePackage` to `servicePackages()`. Do not bypass that registry with another direct registration path.
5. Preserve the production and `NewWithClients` configuration branches and all relevant `ProviderData` outputs. Every entity's Configure handles nil provider data, checks `*shared.ProviderClients`, and diagnoses a missing service client before use.
6. **First ephemeral resource:** this repository currently has no ephemeral registry/output path. Add the Framework's `ProviderWithEphemeralResources` support, `EphemeralResources` aggregation, and `EphemeralResourceData` assignment in both Configure branches. If extending the service-package interface, update all implementations with an empty ephemeral method where appropriate. Verify the exact APIs in the pinned Framework; do not claim existing actions/list wiring covers ephemeral resources.

## Verify locally

Add backend-free tests for meaningful risks: API/state mapping, optional/unknown values, nontrivial validation, missing client diagnostics, credential precedence, omitted service blocks, identity/import parsing, and alias isolation as applicable. Prefer observable behavior over counting registrations or asserting that a constructor returns a pointer. Keep these separate from VCR scenarios; do not create trivial tests merely to add a test file.

Run selected unit tests with explicit package/test filters and `go test ./internal/<service>/...`. Do not call an entire provider test package backend-free without checking its VCR tests. Run `make build` and `make lint` as appropriate; verify affected existing services after shared wiring changes. Identify remaining work for [btp-service-vcr](../btp-service-vcr/SKILL.md), [btp-service-docs](../btp-service-docs/SKILL.md), and the [integration setup](../btp-service-integration/SKILL.md) for a new service. Execute those steps when included in the requested contribution; for an entity-only request, report them as follow-up work.
