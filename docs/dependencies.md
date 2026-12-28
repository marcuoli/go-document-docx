# Released dependency assessment

## Minimal package recheck on 2026-12-28

An isolated trial of official docxgo v2.20.0 still omitted the four specific
declarations described below for New, Open and Render. The SDK remains on
v2.18.0. A consumer can select v2.20.0 through its module graph. When that
writer emits a newly used style, keep its definition and reject collisions
against the input template at style creation. This compatibility behavior
does not repair missing package declarations. See #40.

## Current build selection

Refreshed on 2026-12-15 against the official Go feed, release history and stable
upstream tags. The module, validation scripts and CI require Go 1.27.5.
Validation uses govulncheck v1.11.0.

The direct library releases are etree v1.8.1, CFB v0.2.0, go-ole v1.3.0,
go-atomicfile v0.1.2, docxgo/v2 v2.18.0, okage v0.26.2, x/image v0.49.0, and
x/net v0.65.0. The docxgo v2.17.0 release fixed GHSA-vcgx-h3f5-vvxg,
GHSA-4c8g-v3v2-5v7g, and GHSA-hhwc-8h9m-p72w. The editor retains upstream's
default document-open limits and the SDK's existing package admission. The
upstream editor limits expanded parts to 64 MiB, within the SDK package
reader's 128 MiB ceiling. It also limits the aggregate parsed XML to one
million elements and four million attributes. Editing and template rendering
can reject existing documents that exceed the upstream limits.

The selected graph also uses x/crypto v0.62.0, x/mod v0.44.0, x/sync v0.25.0,
x/sys v0.51.0, x/term v0.49.0, x/text v0.45.0, x/tools v0.54.0,
go-cmp v0.7.0, and Goldmark v1.8.8. x/tools still selects the Goldmark v1
module path. Goldmark v2.2.0 uses a separate module path and requires the
upstream import to change. Telemetry
and the typesetting test utilities have no stable tags and follow the
revisions selected by their upstream consumers. The manifest retains the
existing graph-only constraints.


## Historical qualification

Checked on 2026-11-10 for Go 1.27.3. Final compiler/graph/target and advisory results are retained with validation evidence.

| Module | Selected release | Responsibility and license |
| --- | --- | --- |
| github.com/marcuoli/go-atomicfile | v0.1.1 | First-party atomic publication |
| github.com/mmonterroca/docxgo/v2 | v2.16.0 | General Word model, images, metadata, sections, serialization and supported text replacement; declared MIT |
| github.com/go-filesystems/cfb | v0.2.0 | Compound File Binary writer for embedded TXT attachments; BSD-3-Clause |
| github.com/go-ole/go-ole | v1.3.0 | Optional Windows COM automation through the official upstream release; MIT |
| github.com/beevik/etree | v1.8.1 | Namespace-preserving XML tree operations; BSD 2-Clause |
| golang.org/x/net | v0.62.0 | HTML parser; BSD 3-Clause |

The selected document library's current LICENSE declares MIT and its upstream provenance audit explains historical AGPL snapshots and the rewritten releases. This records the upstream determination rather than an independent legal assessment. No historical AGPL-only snapshot or local dependency fork is used.

Official sources: [docxgo release source](https://github.com/mmonterroca/docxgo/tree/v2.16.0), [license and provenance](https://github.com/mmonterroca/docxgo/blob/v2.16.0/docs/PROVENANCE_AUDIT.md), [etree](https://github.com/beevik/etree/tree/v1.8.1), [Go HTML parser](https://pkg.go.dev/golang.org/x/net/html).

The library's general MergeTemplate operation can clear an adjacent empty field-bearing run. The supported literal ReplaceText operation is used with skipped-layout receipts; unsupported field-adjacent templates return an explicit error. Its retained-template style part also requires new helper-owned definitions to be serialized separately through the official writer and appended to the artifact. Neither adaptation modifies dependency source or claims those upstream limitations are fixed.

Other candidates were assessed before implementation. The narrower high-level table wrappers did not cover the report controls; a licensed runtime was not selected. The broader requirements now justify the opt-in general engine while the small report path keeps its original import surface. Review newly released compatible fixes before the next dependency/build qualification.

All dependencies are consumed as official releases with signed module sums. No local replacement, fork, vendored modification, cache patch or build-time rewriting is part of final validation.

Qualification on 2026-11-11 retains the required Go 1.27.3 toolchain. govulncheck reports GO-2026-6859 (net/http MaxBytesReader header race), fixed in Go 1.27.4, at required-module level; no affected imported package or called symbol was reported for this module or either example binary. This is a bounded scanner result, not proof of exploitability or universal absence of vulnerabilities. No compiler migration is included in the Word compatibility patch. Recheck this advisory at the next configured build review.

The optional Windows-only Word package uses the official go-ole v1.3.0 release without CGO. Upstream source and license: https://github.com/go-ole/go-ole/tree/v1.3.0 . The default portable renderer does not invoke Word. This dependency is not a replacement document engine.

## Minimal-template native Word qualification

Official docxgo v2.16.0 can add theme, web-settings and document-property parts
while retaining a minimal input package's content-type manifest. Native Word
rejects that output when the added parts lack their specific declarations;
LibreOffice and generic ZIP/XML checks can still accept it. This was reproduced
on v0.7.1 and the audit-remediation candidate (#40).

Retain the official release and upstream-only policy. A diagnostic package
with declarations added is evidence only, not a production dependency workaround.
Native Word checks with official docxgo v2.17.0 on 2026-12-10 and v2.18.0 on
2026-12-15 reproduced the missing declarations in synthetic editor and template
outputs. The literal control opened in Word and had the required declarations.
Recheck official releases or supported public configuration before the next
module publication, then qualify editing.New and minimal Open/Render directly
in Word without repair. Complete caller-supplied Word templates are qualified
separately; that result does not resolve the minimal-template path.
