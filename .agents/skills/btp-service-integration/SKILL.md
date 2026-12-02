---
name: btp-service-integration
description: Add or extend service-specific live Terraform integration samples and GitHub Actions in terraform-provider-btp-services, including the aggregate workflow and VCR fixture drift checks. Use when onboarding a service to CI or integrating the next resource into its existing test setup.
---

# Integrate the service into CI

This skill complements, and does not replace, Terraform provider implementation and testing skills. Use `provider-test-patterns` and `run-acceptance-tests` for provider test execution, `terraform-style-guide` for HCL, and `terraform-test` if writing actual `.tftest.hcl` tests. The existing integration samples run Terraform plan/apply/destroy; they are distinct from Go VCR tests.

Do not assume missing facts. Inspect current workflows and service setup; ask the user about unresolved GitHub environment/secrets names, backend prerequisites, cleanup ownership, or test isolation. Continue independent file preparation while waiting. Target Terraform 1.15+ for new contributions and verify the CLI version used by CI supports every selected feature. If a needed complementary skill is unavailable, disclose it and use authoritative documentation.

Repository file paths are relative to the repository root; Markdown links are relative to this skill file.

## Reuse the existing workflow structure

Read:

- `.github/workflows/tf-ctms-integration-test.yml` and `tf-cicd-integration-test.yml`: service workflows with `workflow_dispatch` and `workflow_call`.
- `.github/workflows/integration-test.yml`: aggregate caller using local reusable workflows and inherited secrets.
- `.github/workflows/test.yml`: builds, lint, generated-doc consistency, Go fix checks, version matrix, and per-service fixture drift jobs.
- `.github/scripts/fixtureDriftDetect.sh`: existing fixture comparison behavior.
- `tests/integration_ctms/`, `tests/integration_cicd/`, and `assets/provider-config-ghaction.txt`: sample layout and local-provider installation override.

Use CTMS's explicit handling of plan exit codes and saved-plan apply as the current reference. Do not copy all retry behavior or environment-specific values just because they exist in another workflow.

## Build the service sample

1. Add `tests/integration_<service>/provider.tf` and `main.tf`, plus `variables.tf` only for actual inputs. Use provider source `SAP/btp-services`, a suitable Terraform version constraint, and only the service block under test. Read credentials through its established environment variables.
2. Add the selected resource and its directly related reads/operations to the existing sample when the service already exists. Do not add several unrelated new resources to the implementation/PR.
3. Use Terraform references between managed objects and supply required external prerequisites as documented variables. Do not copy fixed tenant IDs or destination names from CTMS/CI/CD and assume they exist. Ensure a wrong mapping or missing prerequisite gives an actionable failure.
4. Make lifecycle ownership clear: created test objects are destroyed; externally managed prerequisites must not be imported or destroyed by this sample. Use distinct names or serialize access when concurrent runs can collide. Supply secret inputs securely, keep state and plan artifacts out of version control, and avoid logging credentials. Use ephemeral/write-only features where applicable; ordinary sensitive resource attributes can still persist in state.

## Connect workflows and fixture coverage

1. For a new service, add `.github/workflows/tf-<service>-integration-test.yml` using the existing triggers, pinned action references, Go version from `go.mod`, local provider build/install, and dev override. Keep its working path under `tests/integration_<service>`. Do not add automatic production runs as part of onboarding.
2. Resolve the GitHub environment and required secrets from established configuration or user input. Existing services use `btp-services`; verify its suitability for the new service. Scope `BTP_<SERVICE>_*` values to the Terraform steps that need them, including cleanup. Adding YAML references does not provision secrets in GitHub; report external setup still required.
3. Capture `terraform plan -detailed-exitcode` so 0 (no change) and 2 (change) succeed and all other statuses fail, including under shell error handling. Apply the saved plan with the local provider. Retain `if: always()` cleanup and make failed cleanup visible. Use bounded retries only where the operation is safe to retry; do not blindly rerun a failed create/apply that may have changed the backend.
4. Add a service-specific concurrency group with `cancel-in-progress: false` if runs share mutable backend objects. Do not place all services in a global concurrency group.
5. Add the reusable-workflow job in `.github/workflows/integration-test.yml` without changing existing service jobs. Reuse established permissions and secrets handling; add permissions only for demonstrated needs.
6. Add a fixture drift job in `.github/workflows/test.yml` using `.github/scripts/fixtureDriftDetect.sh btpservices/provider/<service>/fixtures/` and `fetch-depth: 0`. Add it with real committed fixtures: the script fails when it processes no files and skips files absent from the comparison revision. Drift checks do not replace redaction review or replay tests.

## Verify and report

Format/check the new service HCL, parse/lint workflow YAML with available tooling, and verify workflow references, paths, secret names, environment, plan statuses, and cleanup conditions. GitHub workflow `on` must remain a string key; avoid rewriting it with YAML 1.1 boolean coercion. Use the locally built provider for validation: a Registry binary cannot validate unreleased schemas. Inspect dev-override behavior before running `terraform init` blindly.

Run live integration only when the backend and requested mutations are already authorized; preparing workflow files does not itself authorize dispatch. Do not request approval again when the user has already authorized that run. If live access is unavailable, finish the local setup and report which checks are static versus executed. Do not claim passing live integration from a dry run, a YAML parse, or VCR replay.

Finish the public-facing prerequisites and examples with [btp-service-docs](../btp-service-docs/SKILL.md).
