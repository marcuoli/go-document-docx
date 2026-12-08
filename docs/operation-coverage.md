# Document operation coverage

The operation inventory accounts for the active reference helpers and legacy wrappers. Private source paths, hashes and original method names remain in the owning source issue's evidence. This public matrix describes reusable capabilities without importing application identities or content.

| Operation | Go API or composition | Contract |
| --- | --- | --- |
| New/reset document state | document.New; editing.New/Open | Per-document state and caption counters replace global resets. |
| Embedded text file | attachment.EmbedText | Self-contained TXT icon in the main body, with an 8 MiB UTF-8 limit. Word for Windows activation is separately qualified. |
| Core properties and contextual values | metadata.WithCoreProperties; editing.SetMetadata; Native.Metadata; report.ScopedTitle; template values | Caller-authored identity, labels and dates. Naming/version/language policy remains outside. |
| Paragraph text, repetition and blank lines | editing.Paragraph/Normal/Paragraph.Append; ordinary Go loops | Literal UTF-8; CRLF normalizes to one soft break; no implicit translation. |
| Font/effects/alignment/spacing/indent | ParagraphOptions, TextStyle, Paragraph.Native | Distances in twips, sizes in half-points; nil effects inherit, explicit false/zero override. |
| Headings and progress | editing.Heading; HeadingProgress | Levels 1–9, explicit page breaks, black default headings and per-editor notifications. |
| Styled body topics and code | ParagraphOptions; editing.Code | Separate body formatting from navigable headings. Code remains literal. |
| Literal code tables | document.Document.CodeTable | Repeated bold black-on-white header and white-on-black Consolas body; splittable body, natural wrapping, no truncation/I/O. Existing 64 MiB aggregate-text/128 MiB expanded-XML bounds apply; fonts and pagination are reader-dependent. |
| Independent table typography | Document.UseUniformTableHeaders; Document.CodeTableWithBodyStyle | Normal header appearance and size apply across regular, compact and code tables on opt-in. Code-body size and signed tracking preserve literal text, Consolas and pagination. |
| Mixed-color literal body paragraphs | document.Document.ParagraphRuns; document.ParagraphRun | Ordered runs with inherited or explicit RGB color, literal whitespace and paragraph-wide bookmarks. Plain paragraph methods retain their behavior. |
| Mixed-color literal cells | document.Cell.Runs; document.CellRun | Ordered spans with inherited/overridden RGB colors and cell-wide bold; preserves literal line breaks and caller-owned labels. Empty Runs retains Cell.Text; nonempty Runs requires empty Text. Cell is slice-bearing and not comparable. |
| Literal cell paragraph alignment | document.Cell.Alignment | Empty inherits; explicit left/center/right/justify applies to Text or Runs without parsing values, changing sibling/header styles or affecting CodeTable policy. Invalid values fail before output. |
| Selected paragraph space before | formatting.SetParagraphSpaceBefore | Exact-style main-document twip overrides with automatic-before disabled; rejects direct/definition line-unit conflicts, preserving other properties and package parts. |
| Literal cell hover text | document.Cell.ScreenTip | Optional internal self-anchor tooltip around unchanged styled runs; no external relationship. Empty preserves output; reader hover and final composed-layout qualification remain caller-owned. |
| Literal internal navigation | document.Cell.Bookmark/LinkTarget; Document.BookmarkNext | Named cell/paragraph destinations with forward references and preflight validation; styled links share one tooltip wrapper; composition remaps imported anchors. See docs/validation/internal-navigation.md for native qualification. |
| Lists and numbered styles | editing.List; editing.NewList/Item | Shared legacy sequences or explicit independent lists, separate bullet/decimal formats, levels 0–8. HTML list boundaries retain separate numbering instances. |
| Captions and object inventories | editing.Caption; caller-owned inventory | Counters start at one; table/figure labels come from the caller. |
| Bookmarks and internal/external links | Paragraph.Bookmark/Link; Table.Link | Unique names and valid targets; external web/mail relationships are never fetched. |
| Horizontal rule and box | Paragraph.Rule | Explicit borders and neutral fill. |
| Contents and page fields | editing.Contents; native field API; existing footer | Word updates field results/page numbers; generation does not paginate. |
| Page dimensions/style/break | document.Options; editing.SetPageLayout/PageBreak; Native sections | Preserve section-local budgets and gutters; no lazy header creation during traversal. |
| Derived styles | editing.ParagraphStyle | New named style definitions are retained with loaded templates. Existing template-style edits through Native follow upstream limitations. |
| Matrix/key-value tables | editing.Table; tabledata.Data/KeyValues | Owned rectangular data; empty data stays empty instead of an invented measurement row. |
| Column selection, transpose and limits | tabledata.Select/Column/Transpose/Limit; HTML Select/SelectNames | Preserve order and identity; duplicate/missing selections fail. |
| Table sorting and display formats | tabledata.Sort/Value; editing.Column.Format | Stable exact numbers, explicit date layouts and binary units; no global locale or coercion of blanks to zero. |
| Grid/preferred/physical-cell widths | tabledata.AvailableWidth/Widths; editing.Table | cm/mm/in/pt/percent, positive widths and proportional scaling under the section budget. |
| Table/cell/row margins | TableOptions.Margins; Table.SetMargins/CellMargins/RowMargins | Explicit twips, including zero. |
| Row/column/cell font and colors | Table.RowStyle/ColumnStyle/CellStyle | Explicit styles/fills with meaningful false/black overrides. |
| Horizontal/vertical alignment and row size | Table.Align/Height; Native cells/rows | Left/top override inheritance; exact heights are opt-in and can clip content. |
| Repeating headers and row splitting | Table.HeaderRows; Native row controls | Standard row-level flags, including explicit false. |
| Single-line cells | editing.Column.SingleLine | No-wrap with fit-text explicitly disabled to avoid character stretching. |
| Display shortening and full-value access | tabledata.Shorten; editing.Column.Ellipsis | Unicode-aware and opt-in; full text remains in a ScreenTip. Print/PDF consumers need their own unshortened evidence. |
| HTML file/table selection and composition | htmlcontent.ReadTable/AppendTable/Append | Bounded reader input; exact ID/summary/column identity, explicit headerless schemas and RGB metadata. |
| Images and inline images | Paragraph.Image; editing.AddImage | Caller-provided PNG/JPEG/GIF bytes, dimensions in twips, preserved aspect ratio when one dimension is zero. |
| Logo artwork | editing.ReadLogo; Logo.CenterInTableCell; Logo.StackBelowPNG | PNG, JPEG, GIF (first frame), BMP, TIFF, still WebP and static SVG with outlines, shapes and gradients. Preserves alpha and fits the original aspect ratio into the caller's bound. Convert text to paths. For features such as embedded images, filters, masks, reusable subtrees and dashed strokes, export the original as transparent PNG. |
| Text/image template rendering | template.Render | Strict literal placeholders and whole-paragraph image placeholders, including represented cells/headers/footers. |
| Closing-page template selection/composition | Caller selection plus template.Compose | Main owns page geometry/header/footer/theme/metadata; copied body/resources have remapped identities. |
| Font embedding and font selection | fonts.Embed; caller asset resolver | Complete caller-provided faces, technical flags, obfuscated parts and valid relationships; no bundled/discovered fonts. |
| Saving/checksum/registration | publication.Publish/PublishSource/Save/FromBytes | Atomic staging/replacement, immutable byte snapshots, installed state, byte count and SHA-512. Registration stays caller-owned. |
| Ordered action summaries and navigation | report/actions.Add; caller sorting/filtering | Opaque risk/impact/priority labels, caller order/visibility and optional fills/bookmarks. No inferred action or clean pass. |
| Source-specific diagnostics, evidence notices and cleanup | Caller | Provider parsing, incomplete-assessment policy, asset/customer lookup, ORM registration, retention and deletion are not document mechanisms. |
| Legacy layout wrappers | Existing primitives and caller configuration | No application-specific templates, notices, slide objects or asset paths are copied. |

## Explicit input limitations

Template rendering supports literal text keys and whole-paragraph image keys. Its 64 MiB output-text budget counts every repeated value before synchronous replacement. It rejects executable Jinja controls/filters, unsupported field/revision/attribute locations, missing keys and layouts skipped by the official replacement API. A PAGE field immediately adjacent to a placeholder can be such a rejected layout; generation preserves the original input and returns an error. It does not silently remove the field.

HTML import supports block prose, inline emphasis/code/links, lists, caller-resolved images and rectangular tables. Nested tables, row/column spans, CSS layout and custom list starts are not a general HTML renderer. Headerless rows require a caller-supplied schema. Unsupported nonempty color metadata fails instead of being silently discarded.

Closing-page composition is deliberately bounded: no multi-section closing bodies, notes/comments, altChunks, tracked changes, picture bullets or reference fields requiring rewrite. Internal hyperlink bookmarks and ordinary lists/images are supported. Main document headers/footers/theme and metadata remain authoritative.

Helper link/style amendments require represented simple layouts. Field-bearing table cells, helper-styled runs after native fields, and shortened/linked merged or complex cells fail explicitly. Use supported native operations for other layouts and qualify their serialized behavior. The preserved-template style adapter guarantees helper-owned new definitions; it does not claim every mutation of an existing native style is retained.

Font collections, subsets and bitmap-only/restricted embedding are unsupported. Package-level synthetic tests verify key/relationship structure; installed-font and reader behavior remains an independent visual qualification.

RenderText substitutes inline literal keys directly in the original Word text nodes. It retains drawings, fields, section properties, source formatting and untouched package parts. Split runs are supported; replacement text uses the first character formatting. It does not replace images or execute Jinja. Keys inside fields/revisions/attributes, keys crossing non-text boundaries, and line-break/tab values fail explicitly.

RenderTextWithOptions can allow an exact, caller-identified simple-field result cache via TextOptions.SimpleFieldResults. The existing instruction remains unchanged and is not executed. Word may overwrite the cached result on refresh; the caller must make its displayed value agree with the referenced content. Complex fields and revisions remain rejected.

Native Word qualification for independent lists uses a complete caller-supplied
Word template and verifies restart strings without repair. Extended editing from
minimal templates has a separate official-backend manifest limitation (#40);
see dependencies.md. Generic ZIP/XML checks or successful LibreOffice rendering
do not establish that path is accepted by native Word.
