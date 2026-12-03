---
name: btp-service-contribution
description: Coordinate a new SAP BTP service or a single service entity contribution in terraform-provider-btp-services, from OpenAPI inputs through provider wiring, recorded tests, integration setup, and documentation. Use for an end-to-end contribution or to identify the next incomplete step.
---

# Contribute a BTP service

These repository skills complement, and do not replace, the Terraform provider implementation and testing skills. Use `provider-configuration`, `provider-resources`, `provider-test-patterns`, and the relevant action, ephemeral-resource, documentation, and Go skills for their respective concerns. This is an existing provider; do not scaffold another provider. If a needed skill is unavailable, report that and consult authoritative Framework documentation before dependent work.

Do not assume missing facts. Read the supplied specifications and current code first; ask the user if a requirement, API behavior, service name, or environment detail remains unclear. Pause only work that depends on the answer and continue independent work. Do not repeatedly ask about facts already supplied or verified.

Repository file paths are relative to the repository root; Markdown links are relative to this skill file.

## Establish the contribution

1. Read applicable repository instructions, `CONTRIBUTING.md`, and the working-tree diff. Preserve unrelated work.
2. Identify the service display name, folder abbreviation, OpenAPI files and versions, and the single resource or entity family to deliver. Use the same service folder under `internal/` and `btpservices/provider/`, and `btpservice_<service>_<entity>` for Terraform names. Confirm unresolved naming before creating a public API.
3. Map the selected API operations to resources, singular/plural data sources, list resources, and applicable actions or ephemeral resources. Record the API source for each decision and questions that the specs do not answer. An API endpoint alone does not establish a suitable Terraform resource lifecycle.
4. Treat Terraform **1.15 and later** as the baseline for new contributions (later than 1.14). Use supported identity/import, list, action, ephemeral, and write-only features where they fit. Check `go.mod`, the installed CLI, and the CI matrix before choosing APIs; a feature introduced after the baseline needs a matching version constraint and tests. Do not downgrade the design to legacy Terraform or change existing services' compatibility incidentally.

## Work in one-resource increments

Each implementation and PR delivers one resource and its directly related data sources, discovery, operations, tests, examples, and docs. For a read-only or action-only contribution, use one coherent entity/operation as the increment. Build only the client models and methods that increment needs. A large OpenAPI file is not a request to implement the entire service.

Include the minimum service configuration and shared registration in the first increment. Reuse it thereafter. Related entities can be omitted only for an evidenced reason (for example, no collection API), not because a step was forgotten. Use existing test prerequisites or ask how to provision missing ones instead of expanding a PR to unrelated resources.

Follow the steps below, opening only the skill needed for the current work:

| Step | Skill | Completion evidence |
| --- | --- | --- |
| API contract and client | [btp-service-api](../btp-service-api/SKILL.md) | Traceable models, entity facades, OAuth transport, backend-free client checks |
| Terraform entities and registration | [btp-service-entities](../btp-service-entities/SKILL.md) | Scoped entity package, service configuration/registry, meaningful unit checks |
| Backend recordings | [btp-service-vcr](../btp-service-vcr/SKILL.md) | Real sanitized fixtures and passing credential-free replay |
| Examples and documentation | [btp-service-docs](../btp-service-docs/SKILL.md) | Examples, generated Registry pages, import/quickstart guides, issue dropdown |
| Live integration setup | [btp-service-integration](../btp-service-integration/SKILL.md) | Service sample, reusable workflow, aggregate job, fixture drift coverage |

Examples can be developed with the entity. Recheck documentation after integration work changes prerequisites. A request for just one step authorizes that step; identify the remaining steps without silently widening the task.

## Keep services independent

- Keep API code in `internal/<service>/{models,client}`, shared API code in `internal/shared`, and Terraform entities in `btpservices/provider/<service>/<entity>/`.
- Share within a service through its `utils` package; use a service `testutils` package when test-only imports would otherwise introduce a provider import cycle. Cross-service Terraform helpers belong in `btpservices/provider/tfutils`.
- Search existing helpers, dependencies, and Framework features before adding code. `internal/shared` currently provides the client container, not a ready-made OAuth library. Reuse established behavior without inventing a generic SDK or refactoring unrelated clients.
- Shared edits must be needed for this contribution: client container, provider configuration/registry, genuinely shared utilities, workflow aggregation, and documentation indexes. Preserve existing service names, schemas, registrations, credential precedence, and fixture behavior. No credential requirement for a service whose block is absent.

## Close the increment

Check the diff against the selected entity and all affected registrations. Run the checks prescribed by the relevant step skills and repository CI. Report unit results, VCR replay results, recordings, live integration results, and generation results separately. A skipped cassette or an unrun live test is not verified coverage. If backend access is missing, complete the authorized local artifacts and identify precisely which recording or live check still needs access; do not claim the contribution is ready.
