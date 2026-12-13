package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"roundfix/internal/app"
	"roundfix/internal/baseline"
	"roundfix/internal/skillhash"
	roundskills "roundfix/skills"
)

const baselineUpdateResultSchema = "roundfix/baseline-update-result/v1"

const (
	baselineUpdateSkillsNotRun   = "not_run"
	baselineUpdateSkillsVerified = "verified"
	baselineUpdateSkillsWarning  = "warning"
	baselineUpdateSkillsSkipped  = "skipped"
	baselineUpdateSkillsFailed   = "failed"
	baselineUpdateSkillsOutdated = "outdated"
	baselineUpdateSkillsMissing  = "missing"
)

type baselineUpdateRequest struct {
	repo            string
	format          string
	confirmation    string
	yes             bool
	adoptSuggested  bool
	decisions       []baseline.DecisionValue
	skipSkills      bool
	skipHistory     bool
	promote         []string
	skillsSourceDir string
}

type baselineUpdateSkillsRequest struct {
	environment commandEnvironment
	stderr      io.Writer
	Repository  string
	ProfileID   string
	SourceDir   string
}

type baselineUpdateSkillDrift struct {
	Skill  string `json:"skill"`
	Reason string `json:"reason"`
}

type baselineUpdateSkillOutdated struct {
	Skill    string `json:"skill"`
	Found    string `json:"found"`
	Required string `json:"required"`
}

type baselineUpdateSkillsResult struct {
	Authoring      *roundskills.AuthoringInstall    `json:"authoring,omitempty"`
	LockUpdated    []string                         `json:"lockUpdated,omitempty"`
	LockUnpinned   []string                         `json:"lockUnpinned,omitempty"`
	Retired        []baseline.InstalledRetiredSkill `json:"retired,omitempty"`
	Deleted        []baseline.InstalledRetiredSkill `json:"deleted,omitempty"`
	Outdated       []baselineUpdateSkillOutdated    `json:"outdated,omitempty"`
	Missing        []baselineUpdateSkillDrift       `json:"missing,omitempty"`
	Status         string                           `json:"status"`
	InstalledCount int                              `json:"installedCount"`
	Installed      []string                         `json:"installed"`
	Restored       []string                         `json:"restored"`
	Drifted        []baselineUpdateSkillDrift       `json:"drifted"`
}

type baselineUpdateSkillsStage func(
	context.Context,
	baselineUpdateSkillsRequest,
) (baselineUpdateSkillsResult, error)

type baselineUpdateSkillsDependencies struct {
	loadAuthoring      func(context.Context, string) (authoringInstallPolicy, error)
	stderr             io.Writer
	recordLock         func(context.Context, string, []string) (baseline.OwnedSkillsLockUpdate, error)
	resolveProjectRoot func(context.Context, string) (string, error)
	install            func(context.Context, roundskills.InstallRequest) (roundskills.InstallResult, error)
	ownedNames         func() []string
	resolveExternal    func(string) ([]string, bool, error)
	checkRepository    func(context.Context, string, []string) (roundskills.RepositoryReadiness, error)
	restore            func(context.Context, baseline.SkillsRestoreRequest) (baseline.SkillsRestorePayload, error)
}

type baselineUpdateResult struct {
	History                  baselineUpdateHistory                `json:"history"`
	Documentation            baselineUpdateDocumentation          `json:"documentation"`
	SchemaVersion            string                               `json:"schemaVersion"`
	Operation                string                               `json:"operation"`
	OK                       bool                                 `json:"ok"`
	State                    string                               `json:"state"`
	Category                 string                               `json:"category,omitempty"`
	Message                  string                               `json:"message,omitempty"`
	NextAction               string                               `json:"nextAction,omitempty"`
	PriorCatalog             baseline.CatalogIdentity             `json:"priorCatalog"`
	CurrentCatalog           baseline.CatalogIdentity             `json:"currentCatalog"`
	FileChanges              []baseline.FileChange                `json:"fileChanges"`
	UnrecordedManagedRegions []baseline.UnrecordedManagedRegion   `json:"unrecordedManagedRegions,omitempty"`
	MisplacedRepositoryRules *[]baseline.MisplacedRepositoryRule  `json:"misplacedRepositoryRules,omitempty"`
	Retention                []baseline.RetentionEvidence         `json:"retention"`
	ClauseDelta              *baseline.ClauseDelta                `json:"clauseDelta,omitempty"`
	Warnings                 []baseline.Finding                   `json:"warnings"`
	DeclaredDecisions        []baseline.DeclaredDecision          `json:"declaredDecisions"`
	NewDecisions             []baseline.DecisionSuggestion        `json:"newDecisions"`
	AdoptedSuggestions       []baseline.DecisionSuggestion        `json:"adoptedSuggestions"`
	UnresolvedProfile        *baseline.UnresolvedProfileDiagnosis `json:"unresolvedProfile,omitempty"`
	PlanDigest               string                               `json:"planDigest,omitempty"`
	ApprovedPlanDigest       string                               `json:"approvedPlanDigest,omitempty"`
	HistoryMoves             []baseline.HistoryMove               `json:"historyMoves,omitempty"`
	VerifiedHistoryMoves     []baseline.HistoryMove               `json:"verifiedHistoryMoves,omitempty"`
	StatusMatrix             *baseline.ResultStatusMatrix         `json:"statusMatrix,omitempty"`
	Skills                   baselineUpdateSkillsResult           `json:"skills"`

	misplacedRulesRoot             string
	misplacedRulesExtensionEnabled bool
}

func runBaselineUpdateCommand(
	ctx context.Context,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
	environment commandEnvironment,
) int {
	return runBaselineUpdateCommandWithSkillsStage(
		ctx,
		args,
		stdout,
		stderr,
		environment,
		runBaselineUpdateSkillsStage,
	)
}

func runBaselineUpdateCommandWithSkillsStage(
	ctx context.Context,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
	environment commandEnvironment,
	skillsStage baselineUpdateSkillsStage,
) int {
	return runBaselineUpdateCommandWithStages(ctx, args, stdout, stderr, environment, baselineUpdateStages{skills: skillsStage, documentation: applyBaselineUpdateDocumentation})
}

type baselineUpdateStages struct {
	skills        baselineUpdateSkillsStage
	documentation func(context.Context, string, baselineDocumentationPlan) (baselineUpdateDocumentation, error)
}

func runBaselineUpdateCommandWithStages(ctx context.Context, args []string, stdout, stderr io.Writer, environment commandEnvironment, stages baselineUpdateStages) int {
	if commandWantsHelp(args) {
		fmt.Fprint(stdout, commandUsage("baseline update"))
		return exitOK
	}
	request, err := parseBaselineUpdateCommand(args)
	jsonOutput := request.format == "json" || baselineUpdateJSONRequested(args)
	if err != nil {
		return writeBaselineUpdateFailure(
			newBaselineUpdateResult(),
			err,
			"invalid",
			"correct the command input and rerun roundfix baseline update",
			exitPreflight,
			jsonOutput,
			stdout,
			stderr,
		)
	}

	if err := refuseNewerBaselineRepository(request.repo); err != nil {
		return writeBaselineUpdateFailure(
			newBaselineUpdateResult(), err, "version",
			"run roundfix upgrade, then rerun roundfix baseline update",
			exitPreflight, jsonOutput, stdout, stderr,
		)
	}
	catalog, err := baseline.LoadEmbeddedCatalog()
	if err != nil {
		return writeBaselineUpdateFailure(
			newBaselineUpdateResult(), err, "execution",
			"repair the embedded Baseline catalog and rerun roundfix baseline update",
			exitRunFailed, jsonOutput, stdout, stderr,
		)
	}
	result := newBaselineUpdateResult()
	if request.skipHistory {
		result.History = newBaselineUpdateHistory("skipped")
	}
	result.CurrentCatalog = baseline.CatalogIdentity{
		SchemaVersion: baseline.CatalogSchemaVersion(),
		Digest:        catalog.Digest(),
	}

	input, resolveErr := baseline.ResolveManifestInput(request.repo, catalog)
	if input.Manifest.CatalogDigest != "" {
		result.misplacedRulesRoot = request.repo
		result.PriorCatalog = baseline.CatalogIdentity{
			SchemaVersion: baseline.CatalogSchemaVersion(),
			Digest:        input.Manifest.CatalogDigest,
		}
	}
	if errors.Is(resolveErr, baseline.ErrNoManifest) {
		result.State = "action_required"
		result.Category = "adoption"
		result.Message = "the repository has no Setup Manifest and cannot be updated"
		result.NextAction = "run roundfix baseline for first adoption, then rerun roundfix baseline update"
		return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
	}
	if resolveErr != nil {
		category := "manifest"
		nextAction := "repair the Setup Manifest or run roundfix baseline for first adoption"
		if input.UnresolvedProfile != nil {
			result.UnresolvedProfile = input.UnresolvedProfile
			nextAction = input.UnresolvedProfile.Action
		}
		return writeBaselineUpdateFailure(
			result, resolveErr, category, nextAction, exitPreflight,
			jsonOutput, stdout, stderr,
		)
	}
	input, declared, err := baseline.DeclareManifestDecisions(input, request.decisions, catalog)
	if err != nil {
		var refusal *baseline.ProfileChangeRefusal
		if errors.As(err, &refusal) {
			nextAction := fmt.Sprintf("change the profile with roundfix baseline plan --repo %s --profile %s --decision preservation.mode=preservation --format json, which carries the recorded decisions, then apply the reviewed plan with roundfix baseline apply --repo %s --plan <plan-file> --confirm-plan <planDigest>", request.repo, refusal.Requested, request.repo)
			return writeBaselineUpdateFailure(result, err, "invalid", nextAction, exitPreflight, jsonOutput, stdout, stderr)
		}

		return writeBaselineUpdateFailure(
			result, err, "invalid",
			"correct the declared decisions and rerun roundfix baseline update",
			exitPreflight, jsonOutput, stdout, stderr,
		)
	}
	result.DeclaredDecisions = declared
	result.NewDecisions = append(result.NewDecisions, input.NewDecisions...)
	if len(input.NewDecisions) != 0 && !request.adoptSuggested {
		ids := baselineUpdateDecisionIDs(input.NewDecisions)
		result.State = "action_required"
		result.Category = "decision"
		result.Message = "the current Baseline catalog requires new decisions: " + strings.Join(ids, ", ")
		result.NextAction = "answer the named decisions through roundfix baseline, or rerun roundfix baseline update with --adopt-suggested"
		return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
	}
	if request.adoptSuggested {
		result.AdoptedSuggestions = append(result.AdoptedSuggestions, input.NewDecisions...)
		for _, suggestion := range input.NewDecisions {
			input.Decisions = append(input.Decisions, baseline.DecisionValue{
				ID:    suggestion.ID,
				Value: suggestion.SuggestedValue,
			})
		}
	}

	executableDirectories, err := environment.executableDirectories("resolve Baseline executable search path")
	if err != nil {
		return writeBaselineUpdateFailure(
			result, err, "invalid",
			"correct the executable search path and rerun roundfix baseline update",
			exitPreflight, jsonOutput, stdout, stderr,
		)
	}
	outcome, err := baseline.BuildPlan(ctx, baseline.PlanRequest{
		WriterVersion:         app.Version,
		Repository:            request.repo,
		ProfileID:             input.ProfileID,
		Decisions:             input.Decisions,
		Preservation:          baseline.RootPreservationRequest{Mode: baseline.PreservationModeManagedRefresh},
		ExecutableDirectories: executableDirectories,
	})
	if err != nil {
		return writeBaselineUpdateOperationFailure(result, err, jsonOutput, stdout, stderr)
	}
	if outcome.Plan == nil {
		result.State = outcome.Result.State
		result.Category = outcome.Result.Category
		result.Message = outcome.Result.Message
		result.NextAction = outcome.Result.NextAction
		result.Warnings = append(result.Warnings, outcome.Result.Warnings...)
		result.ClauseDelta = outcome.Result.ClauseDelta
		exit := exitUnverified
		if outcome.Result.Category == "preflight" {
			exit = exitPreflight
		}
		return writeBaselineUpdateOutcome(result, exit, jsonOutput, stdout, stderr)
	}

	plan := *outcome.Plan
	historyPlan := baselineUpdateHistoryPlan{Report: newBaselineUpdateHistory("skipped")}
	if !request.skipHistory {
		historyPlan = planBaselineUpdateHistory(ctx, request.repo, environment)
	}
	result.History = historyPlan.Report
	if err := historyPlan.promote(ctx, request.promote); err != nil {
		return writeBaselineUpdateFailure(result, err, "invalid", "correct --promote and rerun roundfix baseline update", exitPreflight, jsonOutput, stdout, stderr)
	}
	result.History = historyPlan.Report
	result.PlanDigest, err = historyPlan.digest(plan.PlanDigest)
	if err != nil {
		return writeBaselineUpdateOperationFailure(result, err, jsonOutput, stdout, stderr)
	}
	documentationRoot, err := gitOutput(ctx, request.repo, "rev-parse", "--show-toplevel")
	if err != nil {
		return writeBaselineUpdateOperationFailure(result, err, jsonOutput, stdout, stderr)
	}
	documentationPlan, err := planBaselineUpdateDocumentation(documentationRoot)
	if err != nil {
		return writeBaselineUpdateFailure(result, err, "documentation", "restore .secondbrain-export and docs/adr with git restore, then rerun roundfix baseline update", exitRunFailed, jsonOutput, stdout, stderr)
	}
	result.Documentation = documentationPlan.Report
	result.PlanDigest = documentationPlan.digest(result.PlanDigest)
	var retiredDeletions []baseline.InstalledRetiredSkill
	if !request.skipSkills {
		result.Skills.Retired, err = baseline.InstalledRetiredSkills(request.repo)
		if err != nil {
			return writeBaselineUpdateFailure(result, err, "execution", baselineUpdateSkillsLockNextAction(err), exitRunFailed, jsonOutput, stdout, stderr)
		}
		for _, entry := range result.Skills.Retired {
			if entry.Action == baseline.RetiredSkillDelete {
				retiredDeletions = append(retiredDeletions, entry)
			}
		}
		result.PlanDigest = retiredSkillsPlanDigest(result.PlanDigest, retiredDeletions)
	}
	result.CurrentCatalog = plan.Catalog
	result.FileChanges = append(result.FileChanges, plan.FileChanges...)
	result.FileChanges = append(result.FileChanges, documentationPlan.FileChanges...)
	result.UnrecordedManagedRegions = append(
		result.UnrecordedManagedRegions,
		plan.UnrecordedManagedRegions...,
	)
	result.Retention = append(result.Retention, plan.Retention...)
	result.ClauseDelta = plan.ClauseDelta
	result.Warnings = append(result.Warnings, plan.Warnings...)
	result.HistoryMoves = append(result.HistoryMoves, plan.HistoryMoves...)
	if !request.yes && request.confirmation == "" {
		if !request.skipSkills {
			readiness, err := roundskills.CheckRepositoryWithExternal(ctx, request.repo, nil)
			if err == nil {
				for _, owned := range readiness.Owned {
					if owned.State == roundskills.ReadinessBelow {
						result.Skills.Outdated = append(result.Skills.Outdated, baselineUpdateSkillOutdated{
							Skill: owned.Skill, Found: owned.Found, Required: owned.Minimum,
						})
					}
				}
				sort.Slice(result.Skills.Outdated, func(i, j int) bool {
					return result.Skills.Outdated[i].Skill < result.Skills.Outdated[j].Skill
				})
				if len(result.Skills.Outdated) != 0 {
					result.Skills.Status = baselineUpdateSkillsOutdated
				}
			}
		}
		if !request.skipSkills {
			external, manifestOK, err := resolveExternalSkillRequirement(request.repo)
			if err != nil {
				return writeBaselineUpdateFailure(result, err, "execution", "repair the Setup Manifest and rerun roundfix baseline update", exitRunFailed, jsonOutput, stdout, stderr)
			}
			if manifestOK && len(external) != 0 {
				readiness, checkErr := roundskills.CheckRepositoryWithExternal(ctx, request.repo, external)
				result.Skills.Missing = missingRequiredSkills(input.Manifest.Profile, readiness, checkErr)
				if len(result.Skills.Missing) != 0 {
					result.Skills.Status = baselineUpdateSkillsMissing
				}
			}
		}
		if len(plan.FileChanges) == 0 && len(plan.HistoryMoves) == 0 {
			if len(historyPlan.selected) != 0 {
				result.State = "plan_ready"
				result.Category = "approval"
				result.Message = fmt.Sprintf("guidance matches the current Baseline catalog; %d history unit(s) pending sanitize", len(historyPlan.selected))
				result.NextAction = "review the plan and rerun with --confirm-plan " + result.PlanDigest + ", or use --yes to approve the digest computed in one invocation"
				return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
			}
			if documentationPlan.Report.Status == "pending" {
				result.State, result.Category = "plan_ready", "approval"
				result.Message = fmt.Sprintf("guidance matches the current Baseline catalog; %d documentation change(s) pending", len(documentationPlan.FileChanges))
				result.NextAction = "review the plan and rerun with --confirm-plan " + result.PlanDigest + ", or use --yes to approve the digest computed in one invocation"
				return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
			}
			if len(retiredDeletions) != 0 {
				result.State = "plan_ready"
				result.Category = "approval"
				result.Message = fmt.Sprintf("guidance matches the current Baseline catalog; the approved update deletes %d Retired Skill(s)", len(retiredDeletions))
				result.NextAction = "review the plan and rerun with --confirm-plan " + result.PlanDigest + ", or use --yes to approve the digest computed in one invocation"
				return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
			}
			if len(result.Skills.Missing) != 0 {
				names := make([]string, 0, len(result.Skills.Missing))
				for _, missing := range result.Skills.Missing {
					names = append(names, missing.Skill)
				}
				result.State = "plan_ready"
				result.Category = "approval"
				result.Message = fmt.Sprintf("guidance matches the current Baseline catalog; %d required skill(s) are missing: %s", len(names), strings.Join(names, ", "))
				result.NextAction = "rerun with --yes to restore them from the Setup Snapshot, or restore one with roundfix baseline skills restore --profile " + input.Manifest.Profile + " --skill " + names[0]
				return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
			}
			if len(result.Skills.Outdated) != 0 {
				result.State = "plan_ready"
				result.Category = "approval"
				result.Message = fmt.Sprintf("guidance matches the current Baseline catalog; %d Roundfix-owned skill(s) are older than the ones this binary carries", len(result.Skills.Outdated))
				result.NextAction = "rerun with --yes to refresh the Repository Skill Set, or run roundfix skills install --target project"
				return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
			}
			result.State = "current"
			result.Message = "the repository already matches the current Baseline catalog"
			return writeBaselineUpdateOutcome(result, exitOK, jsonOutput, stdout, stderr)
		}
		result.State = "plan_ready"
		result.Category = "approval"
		result.Message = "managed-refresh plan is ready; repository bytes are unchanged"
		result.NextAction = "review the plan and rerun with --confirm-plan " + result.PlanDigest + ", or use --yes to approve the digest computed in one invocation"
		return writeBaselineUpdateOutcome(result, exitUnverified, jsonOutput, stdout, stderr)
	}

	confirmation := request.confirmation
	if request.yes {
		confirmation = result.PlanDigest
	}
	if confirmation != result.PlanDigest {
		result.State = "action_required"
		return writeBaselineUpdateFailure(result, fmt.Errorf("confirmed Plan Digest %q does not match supplied plan %q", confirmation, result.PlanDigest), "approval", "review the supplied plan and rerun with --confirm-plan "+result.PlanDigest, exitUnverified, jsonOutput, stdout, stderr)
	}
	applyResult, err := baseline.ApplyPlan(ctx, request.repo, plan, plan.PlanDigest)
	if err != nil {
		return writeBaselineUpdateApplyFailure(result, err, jsonOutput, stdout, stderr)
	}
	result.State = applyResult.State
	result.Message = applyResult.Message
	result.NextAction = applyResult.NextAction
	result.ApprovedPlanDigest = result.PlanDigest
	result.VerifiedHistoryMoves = append(result.VerifiedHistoryMoves, applyResult.VerifiedHistoryMoves...)
	result.StatusMatrix = applyResult.StatusMatrix
	result.History, err = applyBaselineUpdateHistory(ctx, request.repo, historyPlan)
	if err != nil {
		result.State = "failed"
		return writeBaselineUpdateFailure(result, err, "history", "restore the History Root with git restore --staged --worktree -- "+historyPlan.historyRoot+" docs/references and git clean -fd -- "+historyPlan.historyRoot+" docs/references, then rerun roundfix baseline update", exitRunFailed, jsonOutput, stdout, stderr)
	}
	result.Documentation, err = stages.documentation(ctx, documentationRoot, documentationPlan)
	if err != nil {
		result.State = "failed"
		return writeBaselineUpdateFailure(result, err, "documentation", "restore .secondbrain-export and docs/adr with git restore, then rerun roundfix baseline update", exitRunFailed, jsonOutput, stdout, stderr)
	}
	if request.skipSkills {
		result.Skills.Status = baselineUpdateSkillsSkipped
	} else {
		skillsResult, skillsErr := stages.skills(ctx, baselineUpdateSkillsRequest{
			environment: environment,
			stderr:      stderr,
			Repository:  request.repo,
			ProfileID:   input.ProfileID,
			SourceDir:   request.skillsSourceDir,
		})
		result.Skills = skillsResult
		if skillsErr != nil {
			exit := exitRunFailed
			if errors.Is(skillsErr, context.Canceled) || errors.Is(skillsErr, context.DeadlineExceeded) {
				exit = exitSIGINT
			}
			return writeBaselineUpdateFailure(
				result,
				fmt.Errorf("refresh repository skills after guidance apply: %w", skillsErr),
				"skills",
				"repair the named skills-stage failure and rerun roundfix baseline update",
				exit,
				jsonOutput,
				stdout,
				stderr,
			)
		}
		result.Skills.Deleted, err = baseline.DeleteRetiredSkills(ctx, request.repo, retiredDeletions)
		if err != nil {
			return writeBaselineUpdateFailure(result, err, "skills", "delete the remaining Retired Skills by hand or rerun roundfix baseline update", exitRunFailed, jsonOutput, stdout, stderr)
		}
		result.Skills.Retired, err = baseline.InstalledRetiredSkills(request.repo)
		if err != nil {
			return writeBaselineUpdateFailure(result, err, "execution", baselineUpdateSkillsLockNextAction(err), exitRunFailed, jsonOutput, stdout, stderr)
		}
	}
	return writeBaselineUpdateOutcome(result, exitOK, jsonOutput, stdout, stderr)
}

func parseBaselineUpdateCommand(args []string) (baselineUpdateRequest, error) {
	request := baselineUpdateRequest{repo: ".", format: "text"}
	flags := flag.NewFlagSet("baseline update", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&request.repo, "repo", ".", "Git worktree or a path inside it")
	flags.StringVar(&request.format, "format", "text", "Output format: text or json")
	flags.StringVar(&request.confirmation, "confirm-plan", "", "Exact Plan Digest reviewed in a previous invocation")
	flags.BoolVar(&request.yes, "yes", false, "Approve the Plan Digest computed in this invocation")
	flags.BoolVar(&request.adoptSuggested, "adopt-suggested", false, "Adopt catalog suggestions for decisions absent from the Setup Manifest")
	flags.Func("decision", "Record or change a decision as id=value; repeat for several decisions", func(raw string) error {
		id, value, ok := strings.Cut(raw, "=")
		id = strings.TrimSpace(id)
		if !ok || id == "" {
			return fmt.Errorf("invalid --decision %q; expected id=value", raw)
		}
		request.decisions = append(request.decisions, baseline.DecisionValue{ID: id, Value: parseBaselineInlineDecision(value)})
		return nil
	})
	flags.Func("promote", "Repository-relative file in a selected legacy folder to copy to docs/references/", func(path string) error { request.promote = append(request.promote, path); return nil })
	flags.BoolVar(&request.skipHistory, "no-history", false, "Skip Pending History planning and conversion")
	flags.BoolVar(&request.skipSkills, "no-skills", false, "Skip the Repository Skill Set refresh")
	flags.StringVar(&request.skillsSourceDir, "skills-source-dir", "", "Offline Git checkout or bare object store for external skill restoration")
	if err := flags.Parse(args); err != nil {
		return baselineUpdateRequest{}, validationError{
			message: fmt.Sprintf("invalid baseline update arguments: %v; run '%s baseline update --help' for usage", err, app.Name),
		}
	}
	if remaining := flags.Args(); len(remaining) != 0 {
		return baselineUpdateRequest{}, validationError{
			message: fmt.Sprintf("unexpected argument %q; run '%s baseline update --help' for usage", remaining[0], app.Name),
		}
	}
	if request.skipHistory && len(request.promote) > 0 {
		return request, validationError{message: fmt.Sprintf("promotion %q: --promote cannot be used with --no-history", request.promote[0])}
	}
	request.repo = strings.TrimSpace(request.repo)
	request.format = strings.TrimSpace(request.format)
	request.confirmation = strings.TrimSpace(request.confirmation)
	request.skillsSourceDir = strings.TrimSpace(request.skillsSourceDir)
	if request.repo == "" {
		return request, validationError{message: "--repo cannot be empty"}
	}
	if request.format != "text" && request.format != "json" {
		return request, validationError{
			message: fmt.Sprintf("unsupported --format %q; use text or json", request.format),
		}
	}
	if request.yes && request.confirmation != "" {
		return request, validationError{message: "--yes and --confirm-plan are mutually exclusive"}
	}
	if request.skillsSourceDir != "" {
		absolute, err := filepath.Abs(request.skillsSourceDir)
		if err != nil {
			return request, validationError{message: fmt.Sprintf("resolve --skills-source-dir: %v", err)}
		}
		request.skillsSourceDir = absolute
	}
	return request, nil
}

func newBaselineUpdateResult() baselineUpdateResult {
	return baselineUpdateResult{
		History:            newBaselineUpdateHistory("current"),
		Documentation:      newBaselineUpdateDocumentation(),
		SchemaVersion:      baselineUpdateResultSchema,
		Operation:          "update",
		FileChanges:        []baseline.FileChange{},
		Retention:          []baseline.RetentionEvidence{},
		Warnings:           []baseline.Finding{},
		DeclaredDecisions:  []baseline.DeclaredDecision{},
		NewDecisions:       []baseline.DecisionSuggestion{},
		AdoptedSuggestions: []baseline.DecisionSuggestion{},
		Skills: baselineUpdateSkillsResult{
			Status:    baselineUpdateSkillsNotRun,
			Installed: []string{},
			Restored:  []string{},
			Drifted:   []baselineUpdateSkillDrift{},
		},
	}
}

func runBaselineUpdateSkillsStage(
	ctx context.Context,
	request baselineUpdateSkillsRequest,
) (baselineUpdateSkillsResult, error) {
	stderr := request.stderr
	if stderr == nil {
		stderr = io.Discard
	}
	return runBaselineUpdateSkillsStageWith(ctx, request, baselineUpdateSkillsDependencies{
		loadAuthoring:      baselineAuthoringLoader(request.environment, stderr),
		stderr:             stderr,
		resolveProjectRoot: defaultResolveSkillsProjectRoot,
		install:            roundskills.Install,
		recordLock:         baseline.RecordInstalledOwnedSkills,
		ownedNames:         roundskills.Names,
		resolveExternal:    resolveExternalSkillRequirement,
		checkRepository:    roundskills.CheckRepositoryWithExternal,
		restore:            baseline.RestoreSkills,
	})
}

func runBaselineUpdateSkillsStageWith(
	ctx context.Context,
	request baselineUpdateSkillsRequest,
	dependencies baselineUpdateSkillsDependencies,
) (baselineUpdateSkillsResult, error) {
	result := baselineUpdateSkillsResult{
		Status:    baselineUpdateSkillsVerified,
		Installed: []string{},
		Restored:  []string{},
		Drifted:   []baselineUpdateSkillDrift{},
	}
	root, err := dependencies.resolveProjectRoot(ctx, request.Repository)
	if err != nil {
		result.Status = baselineUpdateSkillsFailed
		return result, fmt.Errorf("resolve repository root for skills refresh: %w", err)
	}
	var policy authoringInstallPolicy
	if dependencies.loadAuthoring != nil {
		policy, err = dependencies.loadAuthoring(ctx, root)
		if err != nil {
			result.Status = baselineUpdateSkillsFailed
			return result, fmt.Errorf("apply the Authoring Model Declaration: %w", err)
		}
	}
	installed, installErr := dependencies.install(ctx, roundskills.InstallRequest{
		Target:                    "project",
		ProjectDir:                root,
		Authoring:                 policy.Declaration,
		DeferClaudeAuthoringGuard: policy.DeferClaudeAuthoringGuard,
	})
	if installErr != nil {
		result.Status = baselineUpdateSkillsFailed
		return result, fmt.Errorf("apply the Authoring Model Declaration: %w", installErr)
	}
	if !policy.DeferClaudeAuthoringGuard {
		result.Authoring = authoringInstallReport(installed.Authoring)
	}
	if dependencies.stderr != nil {
		writeUncoveredAuthoringNotices(installed.Authoring, dependencies.stderr)
	}
	result.Installed = append(result.Installed, dependencies.ownedNames()...)
	sort.Strings(result.Installed)
	result.InstalledCount = len(result.Installed)
	lockUpdate, err := dependencies.recordLock(ctx, root, result.Installed)
	if err != nil {
		result.Status = baselineUpdateSkillsFailed
		return result, fmt.Errorf("record installed Roundfix skills in skills-lock.json: %w", err)
	}

	result.LockUpdated = lockUpdate.Names()
	result.LockUnpinned = lockUpdate.Unpinned

	external, manifestOK, err := dependencies.resolveExternal(root)
	if err != nil {
		result.Status = baselineUpdateSkillsFailed
		return result, fmt.Errorf("resolve external Repository Skill Set: %w", err)
	}
	if !manifestOK {
		result.Status = baselineUpdateSkillsFailed
		return result, errors.New("resolve external Repository Skill Set: Setup Manifest is unavailable")
	}
	if len(external) == 0 {
		if policy.DeferClaudeAuthoringGuard {
			result.Authoring = authoringInstallReport(installed.Authoring)
		}
		return result, nil
	}

	readiness, checkErr := dependencies.checkRepository(ctx, root, external)
	drifted, err := baselineUpdateExternalDrift(readiness, checkErr)
	if err != nil {
		result.Status = baselineUpdateSkillsFailed
		return result, err
	}
	for _, skill := range drifted {
		restored, restoreErr := restoreBaselineUpdateExternalSkill(
			ctx,
			dependencies.restore,
			baseline.SkillsRestoreRequest{
				Repository: root,
				ProfileID:  request.ProfileID,
				Skills:     []string{skill},
				SourceDir:  request.SourceDir,
			},
		)
		if restoreErr != nil {
			if baselineUpdateSourceUnreachable(restored, restoreErr) {
				result.Drifted = append(result.Drifted, baselineUpdateSkillDrift{
					Skill:  skill,
					Reason: baselineUpdateRestoreReason(restored, restoreErr),
				})
				continue
			}
			result.Status = baselineUpdateSkillsFailed
			return result, fmt.Errorf("restore external skill %q: %w", skill, restoreErr)
		}
		if restored.Applied {
			result.Restored = append(result.Restored, skill)
		}
	}
	if len(result.Drifted) != 0 {
		result.Status = baselineUpdateSkillsWarning
	}
	if policy.DeferClaudeAuthoringGuard {
		result.Authoring = authoringInstallReport(installed.Authoring)
	}
	return result, nil
}

func baselineUpdateExternalDrift(
	readiness roundskills.RepositoryReadiness,
	checkErr error,
) ([]string, error) {
	names := make(map[string]struct{})
	for _, name := range readiness.MissingExternal {
		names[name] = struct{}{}
	}
	if checkErr != nil {
		var readinessErr *roundskills.RepositoryReadinessError
		if !errors.As(checkErr, &readinessErr) || len(readinessErr.MissingExternal) == 0 {
			return nil, fmt.Errorf("inspect external Repository Skill Set: %w", checkErr)
		}
		for _, name := range readinessErr.MissingExternal {
			names[name] = struct{}{}
		}
	}
	drifted := make([]string, 0, len(names))
	for name := range names {
		drifted = append(drifted, name)
	}
	sort.Strings(drifted)
	return drifted, nil
}

func restoreBaselineUpdateExternalSkill(
	ctx context.Context,
	restore func(context.Context, baseline.SkillsRestoreRequest) (baseline.SkillsRestorePayload, error),
	request baseline.SkillsRestoreRequest,
) (baseline.SkillsRestorePayload, error) {
	preview, err := restore(ctx, request)
	if err == nil || baselineUpdateSourceUnreachable(preview, err) {
		return preview, err
	}
	if preview.Finding == nil || preview.Finding.Code != "plan.confirmation.required" || preview.PlanDigest == nil {
		return preview, err
	}
	request.Confirmation = *preview.PlanDigest
	return restore(ctx, request)
}

func baselineUpdateSourceUnreachable(payload baseline.SkillsRestorePayload, err error) bool {
	if payload.Finding != nil && payload.Finding.Code == "source.commit-unavailable" {
		return true
	}
	var restoreErr *baseline.SkillsRestoreError
	return errors.As(err, &restoreErr) && restoreErr.Finding.Code == "source.commit-unavailable"
}

func baselineUpdateRestoreReason(payload baseline.SkillsRestorePayload, err error) string {
	if payload.Finding != nil && strings.TrimSpace(payload.Finding.Message) != "" {
		return strings.TrimSpace(payload.Finding.Message)
	}
	return err.Error()
}

func baselineUpdateDecisionIDs(suggestions []baseline.DecisionSuggestion) []string {
	ids := make([]string, len(suggestions))
	for index, suggestion := range suggestions {
		ids[index] = suggestion.ID
	}
	return ids
}

func writeBaselineUpdateOperationFailure(
	result baselineUpdateResult,
	err error,
	jsonOutput bool,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return writeBaselineUpdateFailure(
			result, err, "execution",
			"rerun roundfix baseline update when the operation can complete",
			exitSIGINT, jsonOutput, stdout, stderr,
		)
	}
	return writeBaselineUpdateFailure(
		result, err, "invalid",
		baselineBoundNextAction(err, "repair the repository or manifest input and rerun roundfix baseline update"),
		exitPreflight, jsonOutput, stdout, stderr,
	)
}

func writeBaselineUpdateApplyFailure(
	result baselineUpdateResult,
	err error,
	jsonOutput bool,
	stdout io.Writer,
	stderr io.Writer,
) int {
	category := string(baseline.ApplyErrorInvalid)
	nextAction := "correct the command input and rerun roundfix baseline update"
	exit := exitPreflight
	state := "failed"
	var applyErr *baseline.ApplyError
	if errors.As(err, &applyErr) {
		category = string(applyErr.Kind)
		nextAction = applyErr.NextAction
		switch applyErr.Kind {
		case baseline.ApplyErrorApproval, baseline.ApplyErrorStale:
			state = "action_required"
			exit = exitUnverified
		case baseline.ApplyErrorExecution, baseline.ApplyErrorVerification:
			exit = exitRunFailed
		}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		category = string(baseline.ApplyErrorExecution)
		nextAction = "rerun roundfix baseline update when the operation can complete"
		exit = exitSIGINT
	}
	result.State = state
	return writeBaselineUpdateFailure(
		result, err, category, nextAction, exit, jsonOutput, stdout, stderr,
	)
}

func writeBaselineUpdateFailure(
	result baselineUpdateResult,
	err error,
	category string,
	nextAction string,
	exit int,
	jsonOutput bool,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if result.State == "" {
		result.State = "failed"
	}
	result.Category = category
	result.Message = err.Error()
	result.NextAction = nextAction
	var guardErr *roundskills.WriteGuardError
	if errors.As(err, &guardErr) {
		fmt.Fprintf(stderr, "%s: skills install failed: %v\n", app.Name, guardErr)
	} else {
		fmt.Fprintf(stderr, "%s: baseline update failed: %v\n", app.Name, err)
	}
	return writeBaselineUpdateOutcome(result, exit, jsonOutput, stdout, stderr)
}

func writeBaselineUpdateOutcome(
	result baselineUpdateResult,
	exit int,
	jsonOutput bool,
	stdout io.Writer,
	stderr io.Writer,
) int {
	// Detect at emission so every post-manifest outcome describes the final bytes,
	// including an apply followed by a failed history or skills stage.
	if result.misplacedRulesRoot != "" {
		rules := []baseline.MisplacedRepositoryRule{}
		result.MisplacedRepositoryRules = &rules
		report, err := baseline.MisplacedRepositoryRules(result.misplacedRulesRoot)
		if err != nil {
			result.Warnings = append(result.Warnings, baseline.Finding{
				Code:    "baseline.misplaced-rules.unread",
				Path:    "docs/agents/setup-context.json",
				Message: err.Error(),
			})
		} else {
			rules = append(rules, report.Rules...)
			result.misplacedRulesExtensionEnabled = report.ExtensionEnabled
		}
	}
	result.OK = exit == exitOK
	if err := writeBaselineUpdateResult(result, jsonOutput, stdout); err != nil {
		fmt.Fprintf(stderr, "%s: baseline update output failed: %v\n", app.Name, err)
		return exitRunFailed
	}
	return exit
}

func writeBaselineUpdateResult(result baselineUpdateResult, jsonOutput bool, stdout io.Writer) error {
	if jsonOutput {
		return json.NewEncoder(stdout).Encode(result)
	}
	fmt.Fprintf(stdout, "Baseline update: %s\n", strings.ReplaceAll(result.State, "_", " "))
	if result.Category != "" {
		fmt.Fprintf(stdout, "Category: %s\n", result.Category)
	}
	if result.Message != "" {
		fmt.Fprintf(stdout, "Result: %s\n", result.Message)
	}
	if result.UnresolvedProfile != nil {
		fmt.Fprintf(stdout, "Profile identity: %s\n", result.UnresolvedProfile.Identity)
		if len(result.UnresolvedProfile.SearchedLocations) == 0 {
			fmt.Fprintln(stdout, "Searched locations: none")
		} else {
			fmt.Fprintf(stdout, "Searched locations: %d\n", len(result.UnresolvedProfile.SearchedLocations))
			for _, location := range result.UnresolvedProfile.SearchedLocations {
				fmt.Fprintf(stdout, "- %s\n", location)
			}
		}
		fmt.Fprintf(stdout, "Repair action: %s\n", result.UnresolvedProfile.Action)
	}
	if result.PriorCatalog.Digest == "" {
		fmt.Fprintln(stdout, "Prior catalog: unavailable")
	} else {
		fmt.Fprintf(stdout, "Prior catalog: %s\n", result.PriorCatalog.Digest)
	}
	if result.CurrentCatalog.Digest != "" {
		fmt.Fprintf(stdout, "Current catalog: %s\n", result.CurrentCatalog.Digest)
	}
	fmt.Fprintf(stdout, "File changes: %d\n", len(result.FileChanges))
	for _, change := range result.FileChanges {
		fmt.Fprintf(stdout, "- %s %s (%d managed entries)\n", change.Action, change.Path, len(change.ManagedEntries))
	}
	if len(result.HistoryMoves) != 0 {
		fmt.Fprintf(stdout, "History moves: %d\n", len(result.HistoryMoves))
		for _, move := range result.HistoryMoves {
			fmt.Fprintf(stdout, "- move %s -> %s (%s)\n", move.From, move.To, move.ContentIdentity)
		}
	}
	if len(result.UnrecordedManagedRegions) != 0 {
		fmt.Fprintf(stdout, "Unrecorded managed regions: %d\n", len(result.UnrecordedManagedRegions))
		for _, region := range result.UnrecordedManagedRegions {
			fmt.Fprintf(stdout, "- Path: %s\n", region.Path)
			fmt.Fprintf(stdout, "  Managed identity: %s\n", region.ManagedID)
			fmt.Fprintf(stdout, "  Reason: %s\n", region.Reason)
			if len(region.RemovedLines) == 0 {
				fmt.Fprintln(stdout, "  Removed lines: no lines removed")
			} else {
				fmt.Fprintln(stdout, "  Removed lines:")
				for _, line := range region.RemovedLines {
					fmt.Fprintf(stdout, "    %s\n", line)
				}
			}
			if region.RemovedLinesTruncated != 0 {
				fmt.Fprintf(stdout, "    ... %d additional lines omitted\n", region.RemovedLinesTruncated)
			}
		}
	}
	if result.MisplacedRepositoryRules != nil {
		rules := *result.MisplacedRepositoryRules
		fmt.Fprintf(stdout, "Misplaced repository rules: %d\n", len(rules))
		for _, rule := range rules {
			identity := ""
			if rule.ManagedID != "" {
				identity = " (managed identity " + rule.ManagedID + ")"
			}
			fmt.Fprintf(stdout, "- %s:%d-%d%s: %s\n", rule.Path, rule.StartLine, rule.EndLine, identity, rule.FirstLine)
			fmt.Fprintf(stdout, "  Move to: %s\n", rule.MoveTo)
		}
		if !result.misplacedRulesExtensionEnabled && len(rules) != 0 {
			fmt.Fprintln(stdout, "Next for misplaced rules: roundfix baseline update --decision repository.extension.enabled=true, then move each passage")
		}
	}
	fmt.Fprintf(stdout, "Retention evidence: %d\n", len(result.Retention))
	for _, evidence := range result.Retention {
		fmt.Fprintf(stdout, "- %s: %s", evidence.FromClause, evidence.Disposition)
		if len(evidence.Targets) != 0 {
			fmt.Fprintf(stdout, " -> %s", strings.Join(evidence.Targets, ", "))
		}
		fmt.Fprintln(stdout)
	}
	if result.ClauseDelta != nil {
		data, err := json.Marshal(result.ClauseDelta.Counts)
		if err != nil {
			return fmt.Errorf("encode clause delta counts: %w", err)
		}
		fmt.Fprintf(stdout, "Clause delta: %s\n", data)
	}
	fmt.Fprintf(stdout, "Declared decisions: %d\n", len(result.DeclaredDecisions))
	for _, decision := range result.DeclaredDecisions {
		value, err := json.Marshal(decision.Value)
		if err != nil {
			return fmt.Errorf("encode declared decision %q: %w", decision.ID, err)
		}
		recorded := "none"
		if decision.Recorded != nil {
			data, err := json.Marshal(decision.Recorded)
			if err != nil {
				return fmt.Errorf("encode recorded decision %q: %w", decision.ID, err)
			}
			recorded = string(data)
		}
		fmt.Fprintf(stdout, "- %s=%s (recorded: %s)\n", decision.ID, value, recorded)
	}
	for _, decision := range result.NewDecisions {
		value, err := json.Marshal(decision.SuggestedValue)
		if err != nil {
			return fmt.Errorf("encode new decision %q: %w", decision.ID, err)
		}
		fmt.Fprintf(stdout, "New decision: %s suggested=%s (%s)\n", decision.ID, value, decision.Summary)
	}
	for _, decision := range result.AdoptedSuggestions {
		value, err := json.Marshal(decision.SuggestedValue)
		if err != nil {
			return fmt.Errorf("encode adopted decision %q: %w", decision.ID, err)
		}
		fmt.Fprintf(stdout, "Adopted suggestion: %s=%s\n", decision.ID, value)
	}
	for _, warning := range result.Warnings {
		fmt.Fprintf(stdout, "Warning: %s: %s: %s\n", warning.Code, warning.Path, warning.Message)
	}
	fmt.Fprintf(stdout, "Skills: %s\n", strings.ReplaceAll(result.Skills.Status, "_", " "))
	fmt.Fprintf(stdout, "Skills installed: %d\n", result.Skills.InstalledCount)
	for _, skill := range result.Skills.Installed {
		fmt.Fprintf(stdout, "- installed %s\n", skill)
	}
	if authoring := result.Skills.Authoring; authoring != nil {
		fmt.Fprintf(stdout, "Authoring models: %d header(s), %d generated subagent(s), %d removed\n", len(authoring.Headers), len(authoring.Subagents), len(authoring.Removed))
		writeGuardReport(authoring.WriteGuard, stdout)
	}
	if len(result.Skills.LockUpdated) != 0 {
		fmt.Fprintf(stdout, "Skills lock updated: %d\n", len(result.Skills.LockUpdated))
		for _, name := range result.Skills.LockUpdated {
			fmt.Fprintf(stdout, "- lock updated %s\n", name)
		}
	}
	for _, name := range result.Skills.LockUnpinned {
		fmt.Fprintf(stdout, "- lock ref removed %s\n", name)
	}
	fmt.Fprintf(stdout, "Skills restored: %d\n", len(result.Skills.Restored))
	for _, skill := range result.Skills.Restored {
		fmt.Fprintf(stdout, "- restored %s\n", skill)
	}
	fmt.Fprintf(stdout, "Skills drifted: %d\n", len(result.Skills.Drifted))
	for _, drift := range result.Skills.Drifted {
		fmt.Fprintf(stdout, "- drifted %s: %s\n", drift.Skill, drift.Reason)
	}
	if len(result.Skills.Outdated) != 0 {
		fmt.Fprintf(stdout, "Skills outdated: %d\n", len(result.Skills.Outdated))
		for _, outdated := range result.Skills.Outdated {
			fmt.Fprintf(stdout, "- outdated %s: found %s, requires %s\n", outdated.Skill, outdated.Found, outdated.Required)
		}
	}
	if len(result.Skills.Missing) != 0 {
		fmt.Fprintf(stdout, "Skills missing: %d\n", len(result.Skills.Missing))
		for _, missing := range result.Skills.Missing {
			fmt.Fprintf(stdout, "- missing %s: %s\n", missing.Skill, missing.Reason)
		}
	}
	if len(result.Skills.Deleted) != 0 {
		fmt.Fprintf(stdout, "Skills deleted: %d\n", len(result.Skills.Deleted))
		for _, deleted := range result.Skills.Deleted {
			fmt.Fprintf(stdout, "- deleted %s: %s\n", deleted.Skill, retiredSkillTargets(deleted))
		}
	}
	if len(result.Skills.Retired) != 0 {
		fmt.Fprintf(stdout, "Skills retired: %d\n", len(result.Skills.Retired))
		for _, retired := range result.Skills.Retired {
			if retired.Action == baseline.RetiredSkillDelete {
				fmt.Fprintf(stdout, "- retired %s: no longer required by the Baseline; the approved update deletes %s\n", retired.Skill, retiredSkillTargets(retired))
				continue
			}
			var reason string
			switch retired.Reason {
			case baseline.RetiredSkillEdited:
				reason = "its copy differs from its skills-lock.json computedHash"
			case baseline.RetiredSkillUnrecorded:
				reason = "skills-lock.json records no computedHash to prove its copy unedited"
			case baseline.RetiredSkillUnsafe:
				reason = "an entry is not a skill folder or a link to .agents/skills"
			}
			fmt.Fprintf(stdout, "- retired %s: kept, %s; delete %s by hand if the repository no longer uses it\n", retired.Skill, reason, retiredSkillTargets(retired))
		}
	}
	if result.PlanDigest != "" {
		printBaselineUpdateHistory(stdout, result.History)
		printBaselineUpdateDocumentation(stdout, result.Documentation)
		fmt.Fprintf(stdout, "Plan Digest: %s\n", result.PlanDigest)
	}
	if result.ApprovedPlanDigest != "" {
		fmt.Fprintf(stdout, "Approved Plan Digest: %s\n", result.ApprovedPlanDigest)
	}
	if len(result.VerifiedHistoryMoves) != 0 {
		fmt.Fprintf(stdout, "Verified history moves: %d\n", len(result.VerifiedHistoryMoves))
		for _, move := range result.VerifiedHistoryMoves {
			fmt.Fprintf(stdout, "- move %s -> %s (%s)\n", move.From, move.To, move.ContentIdentity)
		}
	}
	if result.PlanDigest == "" {
		printBaselineUpdateHistory(stdout, result.History)
		printBaselineUpdateDocumentation(stdout, result.Documentation)
	}
	if result.NextAction != "" {
		fmt.Fprintf(stdout, "Next action: %s\n", result.NextAction)
	}
	return nil
}

func baselineUpdateJSONRequested(args []string) bool {
	for index, arg := range args {
		if arg == "--format=json" || arg == "-format=json" {
			return true
		}
		if (arg == "--format" || arg == "-format") &&
			index+1 < len(args) && strings.TrimSpace(args[index+1]) == "json" {
			return true
		}
	}
	return false
}

// baselineUpdateSkillsLockNextAction names the only step that can make a lock
// of an unsupported version readable; every other lock failure is repaired in
// place.
func baselineUpdateSkillsLockNextAction(err error) string {
	if errors.Is(err, skillhash.ErrUnsupportedLockVersion) {
		return "run roundfix upgrade, then rerun roundfix baseline update"
	}
	return "repair skills-lock.json and rerun roundfix baseline update"
}

func retiredSkillsPlanDigest(digest string, retired []baseline.InstalledRetiredSkill) string {
	var deletions []baseline.InstalledRetiredSkill
	for _, entry := range retired {
		if entry.Action == baseline.RetiredSkillDelete {
			deletions = append(deletions, entry)
		}
	}
	if len(deletions) == 0 {
		return digest
	}
	// This payload contains only strings, bools and slices, so JSON encoding cannot fail.
	data, _ := json.Marshal(struct {
		PlanDigest    string                           `json:"planDigest"`
		RetiredSkills []baseline.InstalledRetiredSkill `json:"retiredSkills"`
	}{digest, deletions})
	hash := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(hash[:])
}

func retiredSkillTargets(entry baseline.InstalledRetiredSkill) string {
	targets := append([]string(nil), entry.Paths...)
	if entry.LockEntry {
		targets = append(targets, "its skills-lock.json entry")
	}
	if len(targets) == 0 {
		return ""
	}
	if len(targets) == 1 {
		return targets[0]
	}
	return strings.Join(targets[:len(targets)-1], ", ") + " and " + targets[len(targets)-1]
}
