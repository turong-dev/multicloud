## General

- PROACTIVELY use context7 mcp when undertaking development work
- This repository is configured for OpenCode AI assistance with specialized agents and skills

## Design

The design documents for the work in this repository are in the `docs/design` directory. When planning and building code the code should adhere to the design.

## OpenCode Agents
- You should PROACTIVELY use the `golang-developer` agent for go code work.
- When working with Dockerfiles, container configurations, or container security, you should PROACTIVELY use the `docker-specialist` agent
- When preparing work for commit or creating pull requests, PROACTIVELY use the `code-reviewer` agent

## Development process and code quality

- A test-driven development approach should be taken.
- Tests do not need to be exhaustive, and should cover the key functionality.
- Tests should not be redundant.
- Tests can be more detailed in core code areas or for more complex functionality.
- Benchmarks tests are currently not a concern.
- When working on old code, consider adding tests to cover the package or specific file being worked on, so that test coverage can be increased.
- When writing code consider the testability of the code, using interfaces where necessary to allow for test implementations.
- All code should be linted and checked for code quality and modernisation using the native go tools - refactor accordingly.
- When writing new code, extraneous functionality should be avoided.
