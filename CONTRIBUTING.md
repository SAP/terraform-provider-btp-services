# Contributing to an SAP Open Source Project

## General Remarks

You are welcome to contribute content (code, documentation etc.) to this open source project.

There are some important things to know:

1. You must **comply to the license of this project**, **accept the Developer Certificate of Origin** (see below) before being able to contribute. The acknowledgement to the DCO will usually be requested from you as part of your first pull request to this project.
2. If you plan to use **generative AI for your contribution**, please see our guideline below.
3. **Not all proposed contributions can be accepted**. Some features may fit another project better or doesn't fit the general direction of this project. Of course, this doesn't apply to most bug fixes, but a major feature implementation for instance needs to be discussed with one of the maintainers first. Possibly, one who touched the related code or module recently. The more effort you invest, the better you should clarify in advance whether the contribution will match the project's direction. The best way would be to just open an issue to discuss the feature you plan to implement (make it clear that you intend to contribute). We will then forward the proposal to the respective code owner. This avoids disappointment.

## Code of Conduct

All members of the project community must abide by the [SAP Open Source Code of Conduct](https://github.com/SAP/.github/blob/main/CODE_OF_CONDUCT.md).
Only by respecting each other we can develop a productive, collaborative community.
Instances of abusive, harassing, or otherwise unacceptable behavior may be reported by contacting [a project maintainer](REUSE.toml).

## Contributing with AI-generated code

As artificial intelligence evolves, AI-generated code is becoming valuable for many software projects, including open-source initiatives. While we recognize the potential benefits of incorporating AI-generated content into our open-source projects there are certain requirements that need to be reflected and adhered to when making contributions.

Please see our [guideline for AI-generated code contributions to SAP Open Source Software Projects](https://github.com/SAP/.github/blob/main/CONTRIBUTING_USING_GENAI.md) for these requirements.

## Engaging in Our Project

We use GitHub to manage reviews of pull requests.

* If you are a new contributor, see: [Steps to Contribute](#steps-to-contribute)

* Before implementing your change, create an issue that describes the problem you would like to solve or the code that should be enhanced. Please note that you are willing to work on that issue.

* The team will review the issue and decide whether it should be implemented as a pull request. In that case, they will assign the issue to you. If the team decides against picking up the issue, the team will post a comment with an explanation.

## Steps to Contribute

Should you wish to work on an issue, please claim it first by commenting on the GitHub issue that you want to work on. This is to prevent duplicated efforts from other contributors on the same issue.

If you have questions about one of the issues, please comment on them, and one of the maintainers will clarify.

## Contributing Code or Documentation

You are welcome to contribute code in order to fix a bug or to implement a new feature that is logged as an issue.

The following rule governs code contributions:

* Contributions must be licensed under the [Apache 2.0 License](./LICENSE).
* Due to legal reasons, contributors will be asked to accept a Developer Certificate of Origin (DCO) when they create the first pull request to this project. This happens in an automated fashion during the submission process. SAP uses [the standard DCO text of the Linux Foundation](https://developercertificate.org/).
* Contributions must follow our [guidelines on AI-generated code](https://github.com/SAP/.github/blob/main/CONTRIBUTING_USING_GENAI.md) in case you are using such tools.

## Service contribution skills

Repository skills live in [`.agents/skills/`](.agents/skills/). Start with
[`btp-service-contribution`](.agents/skills/btp-service-contribution/SKILL.md)
for the full workflow, or select the step you need:

| Skill | Scope |
| --- | --- |
| [`btp-service-api`](.agents/skills/btp-service-api/SKILL.md) | OpenAPI models, entity facades, and the shared authentication flow |
| [`btp-service-entities`](.agents/skills/btp-service-entities/SKILL.md) | Terraform entities, service configuration, provider registration, and unit tests |
| [`btp-service-vcr`](.agents/skills/btp-service-vcr/SKILL.md) | Backend recordings, secret redaction, and credential-free replay |
| [`btp-service-docs`](.agents/skills/btp-service-docs/SKILL.md) | Examples, generated docs, import/quickstart guides, and the issue dropdown |
| [`btp-service-integration`](.agents/skills/btp-service-integration/SKILL.md) | Service integration samples, GitHub Actions, and fixture drift checks |

These skills complement the Terraform provider implementation and testing skills;
they do not replace them. They target Terraform 1.15 and later for new contributions,
keep implementation and PRs focused on one resource and its related entities, and
require clarification when specifications or repository evidence leave a detail
unresolved. Existing services must retain their behavior.

In an agent that supports named skills, start with `$btp-service-contribution`
and provide the service name, OpenAPI sources, and the entity to implement.
Each step can also be used independently. Examples, generated documentation,
guides, and issue intake share one skill because they describe the same implemented
behavior; a separate skill for each small edit would duplicate the completion work.

## Issues and Planning

* We use GitHub issues to track bugs and enhancement requests.

* Please provide as much context as possible when you open an issue. The information you provide must be comprehensive enough to reproduce that issue for the assignee.

## How to Contribute

1. Make sure the change is welcome (see [General Remarks](#general-remarks)).
2. Create a branch by forking the repository and apply your change.
3. Commit and push your change on that branch.
4. Create a pull request in the repository using this branch.
5. Follow the link posted by the CLA assistant to your pull request and accept it, as described above.
6. Wait for our code review and approval, possibly enhancing your change on request.
    - Note that the maintainers have many duties. So, depending on the required effort for reviewing, testing, and clarification, this may take a while.
7. Once the change has been approved and merged, we will inform you in a comment.
8. Celebrate!
