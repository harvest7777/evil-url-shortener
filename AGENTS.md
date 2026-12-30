# AGENTS.md

## No comments

Do not write comments in code. If code needs a comment to be understood, rewrite the code.

- Name magic numbers: `const obviouslyBrokenBelow = 990`, not `990 // fewer means broken`.
- Name intermediate values and extract functions instead of explaining steps in prose.
- No doc comments that restate the function name.
- Applies to Go, SQL migrations, Dockerfiles, and Kubernetes manifests.
