package model

// SelectionReasonKind is the way a skill got into the selection: directly,
// through a source's filter, or indirectly, through the links of other
// selected skills (add_relations).
type SelectionReasonKind string

const (
	// SelectionReasonFilter is a skill a source's subpaths select.
	SelectionReasonFilter SelectionReasonKind = "filter"
	// SelectionReasonRelation is a skill loaded because a selected skill
	// links to it.
	SelectionReasonRelation SelectionReasonKind = "relation"
)

// RelationStep is one referrer in the chain of links that led to a
// relation-selected skill: the skill holding the link and its place in its
// source (entity.Skill.DirOrMarkerPath).
type RelationStep struct {
	Skill string `json:"skill"`
	Path  string `json:"path"`
}

// SelectionReason explains why a skill is in the selection. For
// SelectionReasonFilter it is the filter that selected it: Subpath as
// written in the source's config entry (the source itself is the skill's
// repository key) and Tags as its tag expressions (empty selects every
// skill under the subpaths). For SelectionReasonRelation it is Chain, the
// referrers from the first one down to the skill that directly links to
// this one; the chain's first skill is filter-selected, its own reason
// tells the filter.
type SelectionReason struct {
	Kind    SelectionReasonKind `json:"kind"`
	Subpath string              `json:"subpath,omitempty"`
	Tags    []string            `json:"tags,omitempty"`
	Chain   []RelationStep      `json:"chain,omitempty"`
}
