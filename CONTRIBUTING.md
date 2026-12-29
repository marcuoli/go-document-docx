# Contributing

Use Go 1.27.5 and functional package imports. Keep changes focused and use only official compatible releases.

## Comment convention

Start exported-symbol comments with the symbol name. Explain the observable contract, zero values, inputs and units, ownership, mutation, concurrency, error identity, side effects and partial success when relevant. State limitations precisely; do not promise rendering, font availability or durability beyond the implementation.

Place comments beside non-obvious decisions and explain the concrete problem and chosen behavior. Keep comments current. Avoid obvious restatements, private paths, customer values, secrets, transient investigation notes and originating or consuming application names. Examples use synthetic inputs.

## Maintainer architecture validation

Run the standards check before integration. Set GO_STANDARDS_CLI to the
absolute path of the private go-standards v0.3.0 executable for your host.
Run scripts/validate.ps1 -Standards on Windows amd64 or
bash scripts/validate.sh --standards on Linux amd64. Both verify the pinned
binary digest before scanning .go-standards.json. An absent required tool,
wrong binary or scanner failure stops validation. Setting the path also
enables the check without the flag. Public builds remain independent of
the private executable.

Install the matching private `registry.json` beside the executable in a
trusted read-only directory. The gate checks its SHA-256 and requires exact
entries for `document`, `atomicfile`. Keep the inventory
outside the repository. Verify API compatibility at the pinned SDK version
separately.

Production rules cover comments, dot imports, successful explicit exits,
module replacements, offline operation, consumer imports, desktop automation
and the literal report dependency boundary. Test imports are deliberately
separate because composition tests exercise the extended engine.

## Validation and delivery

Run scripts/validate.ps1 or scripts/validate.sh with project-first external storage. Check formatting, tests, vet, module verification, target builds and applicable advisories. A new layout needs a rendered synthetic example and visual inspection. ZIP/XML tests establish structure and content, not visual rendering in every Word version.

Use an issue, a changelog-bearing PR and bounded independent review. Audit public source and commit metadata before copying to the public distribution repository. Keep immutable releases and record exact qualification limits. Synchronize canonical main and verify removal of issue-owned worktrees before closure.
