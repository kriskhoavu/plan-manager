package workstream

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"

	"kode-stream/internal/common/models"
	gitadapter "kode-stream/internal/git"
	"kode-stream/internal/workspace/scanner"
)

// planBranchSources are the branches the board reads beside the checkout, each with the sources whose patterns match
// it. The checkout and its copy on origin are left out: the checkout's own scan holds them.
func planBranchSources(workspace models.WorkspaceConfig, heads []gitadapter.BranchHead, checkout string) []planBranch {
	branches := []planBranch{}
	for _, head := range heads {
		localName := strings.TrimPrefix(head.Name, "origin/")
		if !head.Remote {
			localName = head.Name
		}
		if localName == checkout {
			continue
		}
		var sources []models.WorkspaceSource
		for _, source := range workspace.Sources {
			if !source.ShowsIn(models.SourceSurfaceWorkstream) {
				continue
			}
			for _, pattern := range source.PlanBranchPatterns() {
				if branchPatternMatches(pattern, localName) {
					sources = append(sources, source)
					break
				}
			}
		}
		if len(sources) > 0 {
			branches = append(branches, planBranch{head: head, sources: sources})
		}
	}
	return branches
}

type planBranch struct {
	head    gitadapter.BranchHead
	sources []models.WorkspaceSource
}

// branchPatternMatches matches a branch name against a pattern in which * matches any run of characters.
func branchPatternMatches(pattern, branch string) bool {
	expression := "^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, `.*`) + "$"
	matched, err := regexp.MatchString(expression, branch)
	return err == nil && matched
}

// loadPlanBranches scans each matching branch from its Git tree, without a checkout. A branch whose commit and
// sources match its last scan is not read again. A branch that cannot be read is a warning.
func (s *Service) loadPlanBranches(ctx context.Context, workspace models.WorkspaceConfig, checkout string) ([]branchItems, []models.ScanWarning) {
	heads, err := s.git.ListBranchHeadsContext(ctx, workspace.Path)
	if err != nil {
		return nil, []models.ScanWarning{{Message: "Could not list plan branches: " + firstLine(err)}}
	}
	result := []branchItems{}
	warnings := []models.ScanWarning{}
	for _, branch := range planBranchSources(workspace, heads, checkout) {
		if err := ctx.Err(); err != nil {
			return result, warnings
		}
		items, err := s.loadPlanBranch(ctx, workspace, branch)
		if err != nil {
			warnings = append(warnings, models.ScanWarning{Message: "Could not read plans on " + branch.head.Name + ": " + firstLine(err)})
			continue
		}
		result = append(result, branchItems{head: branch.head, items: items})
	}
	return result, warnings
}

type branchItems struct {
	head  gitadapter.BranchHead
	items []models.ItemSummary
}

func (s *Service) loadPlanBranch(ctx context.Context, workspace models.WorkspaceConfig, branch planBranch) ([]models.ItemSummary, error) {
	scoped := workspace
	scoped.Sources = branch.sources
	name, ref, commit := branch.head.Name, branch.head.Ref, branch.head.Commit
	sourceHash := sourceConfigurationHash(scoped)
	if metadata, ok, err := s.index.BranchScan(workspace.ID, name); err != nil {
		return nil, err
	} else if ok && metadata.Commit == commit && metadata.SourceMode == "snapshot" && metadata.SourceConfigurationHash == sourceHash {
		return s.index.BranchItems(workspace.ID, name)
	}
	data, err := s.scanner.ScanWithRequestContext(ctx, scanner.ScanRequest{
		Workspace:  scoped,
		Branch:     name,
		BranchRef:  ref,
		Commit:     commit,
		SourceMode: "snapshot",
		Editable:   false,
		Reader:     scanner.NewGitTreeSourceReader(workspace.Path, commit, s.git),
	})
	if err != nil {
		return nil, err
	}
	metadata := models.BranchScanMetadata{
		WorkspaceID:             workspace.ID,
		Branch:                  name,
		BranchRef:               ref,
		Commit:                  commit,
		SourceMode:              "snapshot",
		Editable:                false,
		SourceConfigurationHash: sourceHash,
		ScannedAt:               time.Now().UTC(),
		Warnings:                data.Warnings,
	}
	if err := s.index.ReplaceWorkspaceBranch(workspace.ID, name, data.Items, metadata); err != nil {
		return nil, err
	}
	return s.index.BranchItems(workspace.ID, name)
}

// mergePlans keeps one plan per key: the checkout's, else the one on the branch with the newest commit. Between a
// local branch and its origin copy at the same time, the local one wins.
func mergePlans(checkout []models.ItemSummary, branches []branchItems) []models.ItemSummary {
	merged := append([]models.ItemSummary{}, checkout...)
	taken := map[string]bool{}
	for _, item := range checkout {
		taken[planKey(item)] = true
	}
	ordered := append([]branchItems{}, branches...)
	sort.SliceStable(ordered, func(i, j int) bool {
		a, b := ordered[i].head, ordered[j].head
		if !a.CommittedAt.Equal(b.CommittedAt) {
			return a.CommittedAt.After(b.CommittedAt)
		}
		if a.Remote != b.Remote {
			return !a.Remote
		}
		return a.Name < b.Name
	})
	for _, branch := range ordered {
		for _, item := range branch.items {
			key := planKey(item)
			if taken[key] {
				continue
			}
			taken[key] = true
			merged = append(merged, item)
		}
	}
	return merged
}

// planKey is the key that joins a plan to its ticket and run, compared without case.
func planKey(item models.ItemSummary) string {
	if key := strings.TrimSpace(item.Identifier); key != "" {
		return strings.ToLower(key)
	}
	return strings.ToLower(item.ItemPath)
}

// BranchPlan is a key's plan on a branch other than the checkout.
type BranchPlan struct {
	// Branch names the branch as the board shows it: "feature/X" or "origin/feature/X".
	Branch string
	Commit string
	// Path is the plan's folder in the repository.
	Path string
}

// PlanOnBranch finds the key's plan the board shows from a branch other than the checkout. A plan on the checkout,
// or no plan, is not found. It fetches origin first, so a plan pushed since the last refresh counts, and never moves
// the checkout. A failed fetch reads the branches as they are.
func (s *Service) PlanOnBranch(ctx context.Context, workspaceID, key string) (BranchPlan, bool, error) {
	workspace, err := s.workspace(workspaceID)
	if err != nil {
		return BranchPlan{}, false, err
	}
	_ = s.git.WithWorkspaceMutation(workspace.Path, func() error {
		if s.git.HasRemoteContext(ctx, workspace.Path, "origin") {
			_ = s.git.FetchOriginContext(ctx, workspace.Path)
		}
		return nil
	})
	result, err := s.LoadCheckoutContext(ctx, workspaceID, false)
	if err != nil {
		return BranchPlan{}, false, err
	}
	want := strings.ToLower(strings.TrimSpace(key))
	for _, item := range result.Items {
		if item.SourceMode != "snapshot" || planKey(item) != want || item.Commit == "" {
			continue
		}
		return BranchPlan{Branch: item.Branch, Commit: item.Commit, Path: item.ItemPath}, true, nil
	}
	return BranchPlan{}, false, nil
}
