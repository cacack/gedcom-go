// Package merge provides primitives for combining GEDCOM documents.
//
// This package handles the mechanical bookkeeping of merging — XRef
// remapping and document combination. It deliberately does NOT make
// opinionated decisions about record-level merge policy (which field
// wins, how to score fuzzy duplicates, how to reconcile conflicting
// citations, how to detect "the same person"). That policy belongs in
// the consuming application; see CONSTITUTION.md for the rationale
// ("a library is not an application").
//
// What this package does:
//
//   - RemapXRefs: rewrite every XRef in a document according to a
//     caller-supplied transform, preserving referential integrity.
//   - Combine: merge two documents with a configurable collision
//     strategy (ErrorOnCollision, PrefixDoc2 to prefix the colliding
//     doc2 XRefs, PrefixAllDoc2 to prefix every doc2 XRef, RenumberDoc2, or
//     ZipSharedXRefs to zip documents cut from one master back together),
//     returning a fresh document plus a report describing what was
//     remapped and which header fields and records conflicted.
//   - Individuals and Families: fold one record into another the caller
//     names as the survivor, moving its substructures, repointing every
//     pointer to it and removing it. Whether the two are the same person
//     or family is the caller's decision.
//   - RepeatedEvents and FoldRepeatedEvents: find and fold the events
//     one record holds twice, by the rule RecordMergeOptions.FoldEvents
//     defines.
//   - RepeatedNames and FoldRepeatedNames: the same for the personal names
//     one individual holds twice, by gedcom.SamePersonalName.
//   - FoldSubstructure: fold one substructure of a record into a sibling,
//     in place, keeping each line's layout.
//   - FoldEvent: fold one named event of a record into another, reporting
//     each line it may hold only once that differs as a conflict, and
//     refusing the fold or keeping the dropped value as a note.
//   - Sources and Repositories: the same for source and repository
//     records, reporting a line that may occur only once and differs
//     between the two as a conflict instead of adding it.
//   - Media: the same for multimedia records, folding a link to drop that
//     sits beside a link to keep into it.
//
// What this package does NOT do:
//
//   - Fuzzy matching of individuals, families, or events across
//     documents.
//   - Field-level merge policy (last-write-wins, conflict resolution,
//     evidence weighting).
//   - Deciding which records to deduplicate: Individuals and Families
//     merge only the pair the caller names.
//
// All operations return a new document; inputs are never mutated.
package merge
