---
name: btp-service-api
description: Translate OpenAPI specifications into scoped Go models and service/entity client facades under internal/ in terraform-provider-btp-services. Use when adding or extending a BTP service API client, its OAuth transport, or API contract tests before Terraform entity implementation.
---

# Implement the service API layer

This skill complements, and does not replace, Terraform provider implementation and testing skills. Use the applicable Go skills for client code and `provider-configuration` for the provider/authentication boundary; later entity and acceptance work still needs `provider-resources` and `provider-test-patterns`. If an applicable skill is unavailable, disclose that and consult authoritative documentation.

Do not assume missing facts. Inspect the OpenAPI inputs and repository first; ask the user about unresolved API semantics, conflicting specifications, service naming, or credential mappings before implementing dependent behavior. Continue independent work while waiting. Terraform 1.15+ is the baseline for new contributions; this layer remains independent of Terraform state.

## Read the existing boundaries

- `internal/cicd/models/job.go` and `internal/cicd/models/errors.go`: request/response models, envelopes, typed errors.
- `internal/cicd/client/client_config.go`, `client.go`, `facade.go`, and `facade_jobs.go`: resolved configuration, main transport, service facade, entity operations.
- `internal/ctms/client/client.go`: cancellation-aware token acquisition, redirect handling, and method-aware retries. Reuse relevant behavior rather than blindly copying older differences in CI/CD.
- `internal/shared/provider_clients.go`: the provider's per-service client container.
- `btpservices/provider/cicd_config.go`, `btpservices/provider/ctms_config.go`, and `guides/QUICKSTART.md`: configuration ownership and documented service-key mapping.

Repository file paths are relative to the repository root; Markdown links are relative to this skill file. Inspect the current files; these references are examples, not permission to alter those services.

## Derive the selected API contract

1. Identify every supplied OpenAPI source and version, resolve referenced schemas, and note which document owns each operation when inputs overlap. Keep provenance in the contribution/PR; follow `assets/OpenAPI_cTMS_v2.json` as a repository example if a specification is to be checked in. Ask when versions conflict or a referenced source is missing.
2. Limit implementation to one Terraform resource/entity family and its related read/list/operation endpoints. Establish a compact mapping of operation ID, HTTP method/path, request/response model, status codes, and facade method.
3. Verify identifiers, parent scope, pagination, filters, nullability, required fields, defaults, enums, writable/read-only fields, and response envelopes from the spec. Identify create-result handling, PUT versus PATCH semantics, concurrency headers, async completion, deletion behavior, and API errors where applicable. Ask about gaps; do not invent pagination, read-after-create lookups, retry safety, or undocumented defaults.
4. Search for a suitable existing client/helper and installed dependencies before choosing generation or hand-written models. Follow the repository facade boundary even if a generator helps with models; do not introduce an entire generated SDK for a single resource.

## Build the models and facades

- Put API-only structs and error types in `internal/<service>/models`. Preserve JSON wire names and distinguish omission from explicit `false`, `0`, empty, and `null` where the API does. Use separate create/update/response types when contracts differ. Use typed fields; arbitrary maps are for documented free-form payloads.
- Put resolved configuration and the main HTTP client in `internal/<service>/client`. The transport owns authentication, headers, response-body cleanup, decoding, timeouts, and supported retries. It must not read Terraform config/state or resolve environment variables.
- Expose a concrete `<Service>ClientFacade` with entity facades in `facade_<entities>.go`, following `CicdClientFacade.Jobs`. Related child operations can share their parent's facade, as CI/CD triggers do. Keep Terraform resources calling facades rather than assembling HTTP requests.
- Provide normal construction and an injected `*http.Client` construction path for `httptest` and VCR. The injected client must carry **both OAuth and API traffic**; it does not skip the OAuth flow. Keep tokens and configuration scoped to each facade/provider alias.
- Escape path identifiers and encode queries. Propagate context and preserve documented response headers such as `ETag` or `Location` when callers need them. Return typed API errors that remain recognizable through wrapping. An OAuth 404 must not be treated as a managed resource disappearing.

## Preserve the established OAuth flow

Both existing services use:

1. A complete HTTPS token URL and a service base endpoint, with `client_id`, `client_secret`, optional request timeout, and the provider's user-agent string passed in resolved config.
2. `POST` to the token URL with form-encoded `grant_type=client_credentials`, `Content-Type: application/x-www-form-urlencoded`, and HTTP Basic authentication using the client ID and secret.
3. Decode `access_token` and `expires_in`; cache under a mutex and refresh when within 30 seconds of expiry. For the new client, reject missing tokens and propagate cancellation/errors without exposing credentials.
4. Send `Authorization: Bearer <token>` and `User-Agent` on service calls. The current default request timeout is 60 seconds.

CI/CD and CTMS currently map service-key `api`, `uaa.url` plus `/oauth/token`, `uaa.clientid`, and `uaa.clientsecret` to these inputs. Verify the new service's mapping instead of assuming the JSON layout or base path. Reuse the authentication flow, not tenant values. If the supplied spec contradicts this flow, surface the conflict and ask.

Inspect retry behavior before reusing transport code. In particular, CTMS distinguishes read/delete/token requests from create/update mutations; do not automatically replay a mutation without API evidence that doing so is safe. Keep a new service's special behavior local. Extract into `internal/shared` only when actual reuse justifies it, with checks for affected existing callers.

## Verify and hand off

Use backend-free `httptest` tests for meaningful wire behavior: request encoding (including zero/omitted values), token acquisition and refresh, response envelopes/headers, pagination where supported, and error classification. Add checks for cancellation/retries when that code changes. Avoid constructor-only or getter-only tests.

Run `go test ./internal/<service>/...` with the actual service name and the relevant existing-client checks if shared behavior changed. Hand off verified operations, unresolved contract questions, configuration fields, and remaining entity needs to [btp-service-entities](../btp-service-entities/SKILL.md). Backend recordings are a separate step; mocked HTTP responses are not VCR fixtures.
