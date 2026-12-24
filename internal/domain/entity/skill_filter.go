package entity

// SkillFilter knows whether a skill belongs to a selection (see
// selector.TagsFilter for the filter a source's tag expressions build).
// FetchByPath skips a skill any filter rejects: it is neither validated nor
// remembered. Filters apply to the initial selection only -- a skill loaded
// while following a link (FetchByPathUp) bypasses them.
type SkillFilter interface {
	Accept(*Skill) bool
}
