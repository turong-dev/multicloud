---
name: pr-review
description: Review the open PR for the current branch using the code-reviewer agent
license: MIT
compatibility: opencode
metadata:
  audience: developers
  workflow: code-review
---

## What I do
- Identify the current Git branch and locate the corresponding GitHub PR
- Fetch PR details including description, diff, and changed files
- Extract Jira issue ID from branch name and retrieve ticket description
- Invoke the @code-reviewer agent to perform comprehensive code review
- Compare implementation against Jira ticket requirements and acceptance criteria
- Post the review findings as a comment on the GitHub PR
- Provide actionable feedback on code quality, security, and alignment with requirements

## When to use me
Use this when you need to:
- Review a PR before requesting team review
- Verify implementation matches Jira ticket requirements
- Get automated code quality and security feedback
- Ensure all acceptance criteria are addressed
- Perform pre-merge code review checks

## How I work
1. **Branch Detection**: Identify current Git branch (expected format: YEL-xxxxx-description)
2. **PR Lookup**: Use `gh pr list` to find PR for current branch
3. **Jira Integration**: Extract ticket ID from branch name and fetch issue details using `jira` command
4. **PR Analysis**: Gather PR description, diff, and changed files using `gh pr view` and `gh pr diff`
5. **Code Review**: Invoke @code-reviewer agent with:
   - PR description and changes
   - Jira ticket description and acceptance criteria
   - Request comparison of implementation vs requirements
6. **Report Generation**: Format comprehensive review findings with:
   - Code quality assessment
   - Security concerns
   - Implementation gaps vs ticket requirements
   - Actionable recommendations
7. **Post Comment**: Use `gh pr comment` to post the review as a comment on the PR

## Examples
- "Review the open PR for this branch"
- "Check if the PR implementation matches the Jira ticket"
- "Run a code review on the current PR"
- "Analyze the PR and compare to ticket requirements"

## Prerequisites
- GitHub CLI (`gh`) must be installed and authenticated
- Jira CLI must be configured and available
- Branch must follow naming convention: YEL-xxxxx-description
- Open PR must exist for the current branch
- Jira ticket must exist and be accessible

## Output Format
The review will be posted as a GitHub PR comment with:
- **Header**: Automated review badge (🤖 Automated Code Review)
- **PR Overview**: Title, description, and metadata
- **Ticket Alignment**: Comparison with Jira requirements and acceptance criteria
- **Code Quality**: Issues, best practices, and improvements
- **Security Review**: Potential vulnerabilities and concerns
- **Test Coverage**: Testing adequacy assessment
- **Recommendations**: Prioritized action items (Critical/Important/Minor)
- **Footer**: Attribution to @code-reviewer agent
- Don't use lots of icons, or scoring  (e.g. good, excellent).

## Error Handling
- If no PR found: Suggests creating a PR first
- If branch doesn't match pattern: Asks for ticket ID manually
- If Jira ticket not found: Reviews code without requirement comparison
- If GitHub CLI not available: Provides setup instructions
