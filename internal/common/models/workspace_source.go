package models

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

type SourceSurface string

const (
	SourceSurfaceWorkstream SourceSurface = "workstream"
	SourceSurfaceKnowledge  SourceSurface = "knowledge"
)

// A bare string is a path with defaults: plans shows in Workstream, wiki in Knowledge, others in both.
// PlanBranches names the branches whose copy of the source the board also reads. Nil means the default patterns for
// a Workstream source; an empty list reads the checkout only.
type WorkspaceSource struct {
	Path         string          `json:"path" yaml:"path"`
	ShownIn      []SourceSurface `json:"shownIn" yaml:"shownIn"`
	PlanBranches []string        `json:"planBranches,omitempty" yaml:"planBranches,omitempty"`
}

// DefaultPlanBranches are the branches a person or the harness writes plans on before they merge.
func DefaultPlanBranches() []string {
	return []string{"harness/*", "feature/*"}
}

// PlanBranchPatterns are the branch patterns the board reads this source on. Each matches a local branch and the
// same name on origin.
func (s WorkspaceSource) PlanBranchPatterns() []string {
	if s.PlanBranches != nil {
		return append([]string{}, s.PlanBranches...)
	}
	if s.ShowsIn(SourceSurfaceWorkstream) {
		return DefaultPlanBranches()
	}
	return []string{}
}

func DefaultShownIn(sourcePath string) []SourceSurface {
	switch path.Base(strings.TrimSuffix(strings.ReplaceAll(strings.TrimSpace(sourcePath), "\\", "/"), "/")) {
	case "plans":
		return []SourceSurface{SourceSurfaceWorkstream}
	case "wiki":
		return []SourceSurface{SourceSurfaceKnowledge}
	default:
		return []SourceSurface{SourceSurfaceWorkstream, SourceSurfaceKnowledge}
	}
}

func NewWorkspaceSource(sourcePath string) WorkspaceSource {
	return WorkspaceSource{Path: sourcePath, ShownIn: DefaultShownIn(sourcePath)}
}

func SourceList(paths ...string) []WorkspaceSource {
	sources := make([]WorkspaceSource, 0, len(paths))
	for _, sourcePath := range paths {
		sources = append(sources, NewWorkspaceSource(sourcePath))
	}
	return sources
}

func (s WorkspaceSource) ShowsIn(surface SourceSurface) bool {
	shownIn := s.ShownIn
	if len(shownIn) == 0 {
		shownIn = DefaultShownIn(s.Path)
	}
	for _, candidate := range shownIn {
		if candidate == surface {
			return true
		}
	}
	return false
}

func (s WorkspaceSource) Normalized() (WorkspaceSource, error) {
	planBranches, err := normalizePlanBranches(s.Path, s.PlanBranches)
	if err != nil {
		return WorkspaceSource{}, err
	}
	if len(s.ShownIn) == 0 {
		return WorkspaceSource{Path: s.Path, ShownIn: DefaultShownIn(s.Path), PlanBranches: planBranches}, nil
	}
	seen := map[SourceSurface]bool{}
	for _, surface := range s.ShownIn {
		switch surface {
		case SourceSurfaceWorkstream, SourceSurfaceKnowledge:
			seen[surface] = true
		default:
			return WorkspaceSource{}, fmt.Errorf("source %q: unknown surface %q", s.Path, string(surface))
		}
	}
	shownIn := make([]SourceSurface, 0, 2)
	for _, surface := range []SourceSurface{SourceSurfaceWorkstream, SourceSurfaceKnowledge} {
		if seen[surface] {
			shownIn = append(shownIn, surface)
		}
	}
	return WorkspaceSource{Path: s.Path, ShownIn: shownIn, PlanBranches: planBranches}, nil
}

// normalizePlanBranches trims and deduplicates patterns. A pattern is a branch name in which * matches any run of
// characters, slashes included. It names a local branch; the origin copy is implied.
func normalizePlanBranches(sourcePath string, patterns []string) ([]string, error) {
	if patterns == nil {
		return nil, nil
	}
	normalized := make([]string, 0, len(patterns))
	seen := map[string]bool{}
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		if strings.HasPrefix(pattern, "refs/") || strings.HasPrefix(pattern, "origin/") || strings.HasPrefix(pattern, "/") ||
			strings.HasSuffix(pattern, "/") || strings.Contains(pattern, "..") || strings.ContainsAny(pattern, " \t~^:?[\\") {
			return nil, fmt.Errorf("source %q: invalid plan branch pattern %q", sourcePath, pattern)
		}
		if !seen[pattern] {
			seen[pattern] = true
			normalized = append(normalized, pattern)
		}
	}
	return normalized, nil
}

type workspaceSourceRecord struct {
	Path         string          `json:"path" yaml:"path"`
	ShownIn      []SourceSurface `json:"shownIn,omitempty" yaml:"shownIn,omitempty"`
	PlanBranches *[]string       `json:"planBranches,omitempty" yaml:"planBranches,omitempty"`
}

func (s WorkspaceSource) MarshalJSON() ([]byte, error) {
	shownIn := s.ShownIn
	if len(shownIn) == 0 {
		shownIn = DefaultShownIn(s.Path)
	}
	return json.Marshal(workspaceSourceRecord{Path: s.Path, ShownIn: shownIn, PlanBranches: planBranchesRecord(s.PlanBranches)})
}

func planBranchesRecord(patterns []string) *[]string {
	if patterns == nil {
		return nil
	}
	copied := append([]string{}, patterns...)
	return &copied
}

func (s *WorkspaceSource) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "\"") {
		var sourcePath string
		if err := json.Unmarshal(data, &sourcePath); err != nil {
			return err
		}
		*s = NewWorkspaceSource(sourcePath)
		return nil
	}
	var record workspaceSourceRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	*s = fromRecord(record)
	return nil
}

func (s WorkspaceSource) MarshalYAML() (any, error) {
	shownIn := s.ShownIn
	if len(shownIn) == 0 {
		shownIn = DefaultShownIn(s.Path)
	}
	return workspaceSourceRecord{Path: s.Path, ShownIn: shownIn, PlanBranches: planBranchesRecord(s.PlanBranches)}, nil
}

func (s *WorkspaceSource) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		var sourcePath string
		if err := node.Decode(&sourcePath); err != nil {
			return err
		}
		*s = NewWorkspaceSource(sourcePath)
		return nil
	}
	var record workspaceSourceRecord
	if err := node.Decode(&record); err != nil {
		return err
	}
	*s = fromRecord(record)
	return nil
}

func fromRecord(record workspaceSourceRecord) WorkspaceSource {
	source := WorkspaceSource{Path: record.Path, ShownIn: record.ShownIn}
	if len(record.ShownIn) == 0 {
		source = NewWorkspaceSource(record.Path)
	}
	if record.PlanBranches != nil {
		source.PlanBranches = append([]string{}, (*record.PlanBranches)...)
	}
	return source
}

func (w WorkspaceConfig) SourcePaths() []string {
	return sourcePaths(w.Sources)
}

func (w WorkspaceConfig) SourcesShownIn(surface SourceSurface) []string {
	return sourcesShownIn(w.Sources, surface)
}

func (w WorkspaceInput) SourcePaths() []string {
	return sourcePaths(w.Sources)
}

func sourcePaths(sources []WorkspaceSource) []string {
	paths := make([]string, 0, len(sources))
	for _, source := range sources {
		paths = append(paths, source.Path)
	}
	return paths
}

func sourcesShownIn(sources []WorkspaceSource, surface SourceSurface) []string {
	paths := make([]string, 0, len(sources))
	for _, source := range sources {
		if source.ShowsIn(surface) {
			paths = append(paths, source.Path)
		}
	}
	return paths
}
