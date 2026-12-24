package skill_selector

import (
	"fmt"
	"strings"

	"github.com/InsonusK/go-ai-skill-manager/internal/domain/entity"
	"github.com/InsonusK/go-ai-skill-manager/internal/domain/services/tags"
)

// TagsFilter accepts the skills whose tags (the "tags" property of the
// marker's frontmatter, see Tags) match every tag expression -- the tag
// language of services/tags: boolean operators ("&", "|", "!", parens) and
// hierarchical patterns ("a/*", "a/**", "*"). A skill with no tags matches
// only expressions that don't ask for any tag.
type TagsFilter struct {
	expressions []string
}

var _ entity.SkillFilter = TagsFilter{}

// NewTagsFilter builds a TagsFilter from tag expressions, rejecting an
// expression that doesn't parse.
func NewTagsFilter(expressions []string) (TagsFilter, error) {
	for _, expr := range expressions {
		if _, err := tags.Match(nil, []string{expr}); err != nil {
			return TagsFilter{}, fmt.Errorf("invalid tags %q: %w", expr, err)
		}
	}
	return TagsFilter{expressions: expressions}, nil
}

// Accept implements entity.SkillFilter. The expressions are known to parse
// (NewTagsFilter checked), so a parse error here reports as a rejection.
func (f TagsFilter) Accept(skill *entity.Skill) bool {
	ok, err := tags.Match(Tags(skill), f.expressions)
	return err == nil && ok
}

// Tags reads the skill's tags from its document: the "tags" frontmatter
// property, a string or a list of strings.
func Tags(s *entity.Skill) []string {
	raw := s.Document.Properties["tags"]
	if text, ok := raw.(string); ok {
		return []string{strings.TrimSpace(text)}
	}
	out := []string{}
	if list, ok := raw.([]any); ok {
		for _, v := range list {
			if text, ok := v.(string); ok {
				out = append(out, strings.TrimSpace(text))
			}
		}
	}
	return out
}
