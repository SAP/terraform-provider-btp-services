---
name: btp-service-docs
description: Complete service contribution examples and documentation in terraform-provider-btp-services, including tfplugindocs inputs and generated pages, service subcategories, provider examples, import and quickstart guides, and the bug-report service dropdown. Use when documenting a new service or one added entity.
---

# Complete examples and service documentation

This skill complements, and does not replace, `provider-docs`, `terraform-style-guide`, and the Terraform implementation/testing skills. Use `provider-resources`, `provider-actions`, `provider-ephemeral-resources`, and `provider-test-patterns` as needed to verify the behavior being documented. Use `terraform-search-import` for discovery/import examples where relevant. If a needed skill is missing, disclose it and consult authoritative documentation.

Do not assume missing facts. Read the implemented schema, verified API behavior, and current documentation; ask the user about unresolved service names, offerings/plans, credential mapping, prerequisites, or import support. Continue independent documentation work while waiting. Target Terraform 1.15+ for new contributions and declare any higher feature requirement consistently with code and tests.

Repository file paths are relative to the repository root; Markdown links are relative to this skill file.

## Add examples as generation inputs

Use the exact registered Terraform type names, including `btpservice_`, as example directory names. Document only the selected resource and its directly related entities in this increment.

| Entity kind | Example location |
| --- | --- |
| Managed resource | `examples/resources/<terraform_type>/resource.tf` |
| Supported resource import | `examples/resources/<terraform_type>/import.sh` |
| Singular data source | `examples/data-sources/<singular_type>/data-source.tf` |
| Plural data source | `examples/data-sources/<plural_type>/data-source.tf` |
| List resource | `examples/list-resources/<terraform_type>/list-resource.tfquery.hcl` |
| Action | `examples/actions/<terraform_type>/action.tf` |
| Ephemeral resource, if added | `examples/ephemeral-resources/<terraform_type>/ephemeral-resource.tf`; verify against the pinned generator before creating the first one |

Read existing job, CTMS node, list, and action examples. Give each type a minimal meaningful example; add another only when it explains a real behavior. Use references for dependencies and explain required external objects. Keep credentials and tenant values out of examples. Reuse supported HCL/Framework features rather than inventing helper resources for operations now represented by actions or ephemeral resources.

Resource import examples must agree with the implementation and tests: correct ID format, required parent/provider scope, and identity import where supported. Document identity-based import through the appropriate template when it is not rendered from `import.sh`. Do not create a misleading import script for an unsupported resource or claim data sources/actions/ephemeral resources can be imported into managed state.

## Update documentation sources, then generate

1. Write useful `MarkdownDescription` values in the entity schema and service provider block, including defaults, required scopes, secret handling, and limitations supported by evidence. Keep descriptions consistent with validators and tests.
2. For a new service, extend `examples/provider/provider.tf` and `templates/index.md.tmpl` with its optional block, environment variables, and verified authentication mapping. Preserve existing services and explain that only selected service blocks are needed.
3. Add one `<service>:<display label>` entry to `docs/subcategories.map` if absent. This maps generated service filename prefixes to Registry categories.
4. Use existing templates in `templates/`; introduce an entity-specific template only when required information cannot be expressed by the schema and standard examples. See `templates/resources/ctms_node.md.tmpl` for identity/import detail.
5. Inspect `main.go` and `Makefile`, then run `make generate`. The current `go:generate` command pins `tfplugindocs`, and the Make target applies subcategories after generation. Running only `go generate` misses that post-processing. Do not hand-edit generated pages in `docs/`; `docs/subcategories.map` is the maintained exception.
6. Inspect generated pages for every added type, rendered examples/import instructions, correct subcategory, and provider configuration. Include generated changes. Investigate unrelated generated changes instead of silently committing churn or reverting pre-existing user edits. Do not upgrade the doc generator speculatively; establish a concrete unsupported-feature need first.

## Complete repository guides and issue intake

These are maintained source documents, independent of Registry generation:

- `guides/IMPORT.md`: add the service section on first introduction and a resource row per contribution. Derive Yes/No and limitations from implemented/tested import behavior, including supported identity fields and provider scope. Update relevant dates when changing the stated overview; do not copy stale claims from another service.
- `guides/QUICKSTART.md`: extend the service/marketplace/block/environment-prefix table, prerequisites, credential mapping, credential exports, and a useful first configuration/read. Reuse its entitlement → instance → service key → provider flow. Verify offering/plan names and JSON field paths; do not assume every new service uses the same marketplace plan or service-key layout.
- `.github/ISSUE_TEMPLATE/bug_report.yaml`: find the dropdown with `id: service` and append the verified display name once. Preserve existing choices, required validation, and valid default index. Add the option only on first service introduction, not for every new resource. Do not use this task to repair unrelated pre-existing omissions unless requested.

## Verify the result

Run Terraform formatting for changed examples; explicitly include list query files and other file kinds that the existing `*.tf` CI loop might miss. Validate runnable examples against the local provider when possible and prerequisites are known; formatting alone does not verify schema or backend behavior. Check local links, matching resource names, no credential leaks, and consistency among code, examples, generated docs, quickstart, import overview, and issue choices.

Check generation reproducibility against the generated output (a second run should make no additional changes), and use `git diff --check`. Report generation/format/validation results accurately, including unavailable tools or external prerequisites. Do not run examples against a live backend just to document them without authorization for those operations.
