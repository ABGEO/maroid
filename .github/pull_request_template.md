<!--
The title is the commit message: <type>(<scope>): <description>.
specs/guidelines/git.md holds the types and the scopes.
-->

## Change

<!-- What changes and why. Link the issue: "Closes #123". -->

## Specification

<!--
Full lane: link the requirements and the spec in specs/features/<key>/.
Fast lane: name the identifier that the change restores, for example PLG-005.
-->

## Checks

- [ ] Each commit is signed off (`git commit -s`).
- [ ] The commands of `BLD-001` pass for each part that I changed.
- [ ] Each new test cites the identifier of its scenario.
- [ ] The documents and the comments follow `LNG`.
