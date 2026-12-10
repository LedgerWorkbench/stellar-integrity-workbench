package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/assertion"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/corpus"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/reporting"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/reportsafety"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/source/localfile"
)

type runConfig struct {
	ManifestPath    string
	InputRoot       string
	InputObject     string
	OutputDir       string
	AdapterID       string
	CompareAdapters string
	Operation       string
	JSONOutput      bool
	TimeoutMs       int64
	MaxInputBytes   int64
	MaxOutputBytes  int64

	// Unexported overrides used only by in-process unit tests; CLI invocations
	// resolve binaries and scripts from trusted startup locations.
	adapterBinaryPath   string
	nodeBinaryPath      string
	jsAdapterScriptPath string
	rustBinaryPath      string
}

type workerError struct {
	ExitCode int
	Code     string
	Message  string
	Cause    error
}

func (e *workerError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *workerError) Unwrap() error {
	return e.Cause
}

type jsonErrorEnvelope struct {
	Status  string `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func executeRun(ctx context.Context, cfg runConfig, logger *slog.Logger) ([]byte, int, error) {
	if err := validateRunConfig(&cfg); err != nil {
		return nil, exitUsageError, err
	}

	adapterID := strings.TrimSpace(cfg.AdapterID)
	if adapterID == "" {
		adapterID = adapter.AdapterIDGoIngest
	}
	if adapterID != adapter.AdapterIDGoIngest && adapterID != adapter.AdapterIDJSXDR && adapterID != adapter.AdapterIDRustXDR {
		return nil, exitAdapterError, &workerError{
			ExitCode: exitAdapterError,
			Code:     "unknown_adapter",
			Message:  fmt.Sprintf("unsupported adapter ID %q", adapterID),
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, exitCancelled, &workerError{
			ExitCode: exitCancelled,
			Code:     "run_cancelled",
			Message:  "run cancelled before execution started",
			Cause:    err,
		}
	}

	runID, err := generateRunID()
	if err != nil {
		return nil, exitInternalError, &workerError{
			ExitCode: exitInternalError,
			Code:     "run_id_generation_failed",
			Message:  "failed to generate run ID",
			Cause:    err,
		}
	}

	startedAt := time.Now().UTC()
	run := &domain.Run{
		RunID:     runID,
		AdapterID: adapterID,
		State:     domain.RunStateQueued,
		StartedAt: startedAt,
	}

	domainCase, store, verifiedInput, exitCode, err := loadAndVerifyCaseAndInput(cfg, run)
	if err != nil {
		return nil, exitCode, err
	}
	defer store.Close()

	// Step 4: Execute allowlisted adapter via ProcessRunner.
	run.State = domain.RunStateDecoding
	adapter.Init()
	reg, err := buildProductionRegistry(cfg, adapterID == adapter.AdapterIDJSXDR, adapterID == adapter.AdapterIDRustXDR)
	if err != nil {
		return nil, exitAdapterError, &workerError{
			ExitCode: exitAdapterError,
			Code:     "adapter_registry_failed",
			Message:  "failed to initialize production adapter registry",
			Cause:    err,
		}
	}

	spec, err := reg.Lookup(adapterID)
	if err != nil {
		return nil, exitAdapterError, &workerError{
			ExitCode: exitAdapterError,
			Code:     "unknown_adapter",
			Message:  fmt.Sprintf("adapter %q is not registered", adapterID),
			Cause:    err,
		}
	}
	run.AdapterID = spec.ID

	runner, err := adapter.NewProcessRunner(adapter.ProcessRunnerConfig{
		Registry: reg,
	})
	if err != nil {
		return nil, exitAdapterError, &workerError{
			ExitCode: exitAdapterError,
			Code:     "adapter_runner_failed",
			Message:  "failed to initialize adapter process runner",
			Cause:    err,
		}
	}

	target := adapter.RequestTarget{
		AdapterID:      spec.ID,
		AdapterVersion: spec.Version,
		SDKVersion:     spec.SDKVersion,
	}

	run.State = domain.RunStateProcessing
	adapterOut, runErr := runner.Run(ctx, adapter.RunParams{
		RunID:       runID,
		CaseID:      domainCase.CaseID,
		Operation:   cfg.Operation,
		InputFormat: domainCase.Input.Format,
		Target:      target,
		Limits: adapter.RequestLimits{
			TimeoutMs:      cfg.TimeoutMs,
			MaxInputBytes:  cfg.MaxInputBytes,
			MaxOutputBytes: cfg.MaxOutputBytes,
		},
	}, verifiedInput)
	if runErr != nil {
		exitCode := exitAdapterError
		errCode := "adapter_execution_failed"
		if errors.Is(runErr, adapter.ErrAdapterCancelled) || errors.Is(ctx.Err(), context.Canceled) {
			exitCode = exitCancelled
			errCode = "run_cancelled"
			run.State = domain.RunStateCancelled
		} else {
			run.State = domain.RunStateFailed
		}
		return failAndPersistEvidence(
			cfg.OutputDir, domainCase, run, startedAt, verifiedInput, target, nil, spec.SupportedAssertions,
			exitCode, errCode, "adapter_execution_and_evidence_failed",
			"adapter execution did not complete", runErr,
		)
	}

	if adapterOut.Result.Execution.Status != adapter.ExecutionStatusCompleted || adapterOut.ActualExitCode != 0 {
		return failAndPersistEvidence(
			cfg.OutputDir, domainCase, run, startedAt, verifiedInput, target, adapterOut, spec.SupportedAssertions,
			exitAdapterError, "adapter_decode_failed", "adapter_decode_and_evidence_failed",
			fmt.Sprintf("adapter reported execution status %q (exit code %d)", adapterOut.Result.Execution.Status, adapterOut.ActualExitCode),
			nil,
		)
	}

	// Step 5: Strictly decode semantic projection when non-null.
	var domainProj *domain.SemanticProjection
	if adapterOut.Result.SemanticProjection != nil {
		_, _, mappedProj, _, err := parseAndMapProjection(cfg.Operation, *adapterOut.Result.SemanticProjection, false)
		if err != nil {
			return failAndPersistEvidence(
				cfg.OutputDir, domainCase, run, startedAt, verifiedInput, target, adapterOut, spec.SupportedAssertions,
				exitAdapterError, "invalid_semantic_projection", "invalid_semantic_projection_and_evidence_failed",
				"failed to decode adapter semantic_projection", err,
			)
		}
		domainProj = mappedProj
	}

	// Step 6: Evaluate assertions using Unit 6.
	run.State = domain.RunStateAsserting
	projRefSuffix := "v1"
	if cfg.Operation == adapter.OperationDecodeLedgerOperations {
		projRefSuffix = "ops-1"
	}
	evidenceRefs := []string{
		"logical://input/sha256/" + verifiedInput.SHA256(),
		fmt.Sprintf("logical://adapter/%s/semantic-projection/%s", spec.ID, projRefSuffix),
	}
	eval, err := assertion.Evaluate(domainCase.Expectations, assertion.EvaluationInput{
		Projection:          domainProj,
		VerifiedInputSHA256: verifiedInput.SHA256(),
		SupportedKinds:      spec.SupportedAssertions,
		EvidenceRefs:        evidenceRefs,
	})
	if err != nil {
		return failAndPersistEvidence(
			cfg.OutputDir, domainCase, run, startedAt, verifiedInput, target, adapterOut, spec.SupportedAssertions,
			exitInternalError, "assertion_evaluation_failed", "assertion_evaluation_and_evidence_failed",
			"assertion evaluation failed", err,
		)
	}

	// Step 7 & 8 & 9: Complete run, write/verify evidence bundle, render/write reports.
	run.State = domain.RunStateReporting
	completedAt := time.Now().UTC()
	if completedAt.Before(startedAt) {
		completedAt = startedAt
	}
	outcome := eval.Outcome
	run.State = domain.RunStateCompleted
	run.Outcome = &outcome
	run.CompletedAt = &completedAt

	_, jsonReport, err := persistBundleAndReports(cfg.OutputDir, evidence.BuildInput{
		Case:                    domainCase,
		Run:                     run,
		VerifiedInput:           verifiedInput,
		AdapterTarget:           target,
		AdapterOutput:           adapterOut,
		Assertions:              eval.Results,
		SupportedAssertionKinds: spec.SupportedAssertions,
		Worker:                  workerBuildMetadata(),
		Operation:               cfg.Operation,
	})
	if err != nil {
		if errors.Is(err, reportsafety.ErrUnsafeReportContent) {
			return nil, exitInputError, &workerError{
				ExitCode: exitInputError,
				Code:     "unsafe_report_content",
				Message:  "evidence or report rejected due to disallowed sensitive content",
				Cause:    err,
			}
		}
		return nil, exitInternalError, &workerError{
			ExitCode: exitInternalError,
			Code:     "evidence_or_report_failed",
			Message:  "failed to persist verified evidence bundle and reports",
			Cause:    err,
		}
	}

	exitCode = outcomeToExitCode(outcome)
	logger.InfoContext(ctx, "workbench-worker completed",
		"run_id", runID,
		"adapter_id", spec.ID,
		"case_id", domainCase.CaseID,
		"state", run.State,
		"outcome", outcome,
		"exit_code", exitCode,
	)
	return jsonReport, exitCode, nil
}

func executeCompare(ctx context.Context, cfg runConfig, logger *slog.Logger) ([]byte, int, error) {
	if err := validateRunConfig(&cfg); err != nil {
		return nil, exitUsageError, err
	}
	if err := ctx.Err(); err != nil {
		return nil, exitCancelled, &workerError{
			ExitCode: exitCancelled,
			Code:     "run_cancelled",
			Message:  "comparison cancelled before execution started",
			Cause:    err,
		}
	}

	comparisonID, err := generatePrefixedID("cmp_")
	if err != nil {
		return nil, exitInternalError, &workerError{
			ExitCode: exitInternalError,
			Code:     "comparison_id_generation_failed",
			Message:  "failed to generate comparison ID",
			Cause:    err,
		}
	}

	adapterIDs, errCode, exitCode, err := resolveCompareAdapters(cfg.CompareAdapters)
	if err != nil {
		return nil, exitCode, &workerError{
			ExitCode: exitCode,
			Code:     errCode,
			Message:  err.Error(),
			Cause:    err,
		}
	}

	domainCase, store, verifiedInput, exitCode, err := loadAndVerifyCaseAndInput(cfg, nil)
	if err != nil {
		return nil, exitCode, err
	}
	defer store.Close()

	needJS, needRust := false, false
	for _, id := range adapterIDs {
		if id == adapter.AdapterIDJSXDR {
			needJS = true
		}
		if id == adapter.AdapterIDRustXDR {
			needRust = true
		}
	}

	adapter.Init()
	reg, err := buildProductionRegistry(cfg, needJS, needRust)
	if err != nil {
		return nil, exitAdapterError, &workerError{
			ExitCode: exitAdapterError,
			Code:     "adapter_registry_failed",
			Message:  "failed to initialize production adapter registry for comparison",
			Cause:    err,
		}
	}

	runner, err := adapter.NewProcessRunner(adapter.ProcessRunnerConfig{
		Registry: reg,
	})
	if err != nil {
		return nil, exitAdapterError, &workerError{
			ExitCode: exitAdapterError,
			Code:     "adapter_runner_failed",
			Message:  "failed to initialize adapter process runner",
			Cause:    err,
		}
	}

	outcomes := make([]compareAdapterOutcome, 0, len(adapterIDs))
	runRefs := make([]evidence.ComparisonRunRef, 0, len(adapterIDs))
	allSucceeded := true
	var succeededV1 []evidence.AdapterProjectionInput
	var succeededOps []evidence.AdapterOperationProjectionInput
	for _, id := range adapterIDs {
		out := runSingleAdapterForCompare(ctx, cfg, reg, runner, id, domainCase, verifiedInput)
		outcomes = append(outcomes, out)
		runRefs = append(runRefs, out.runRef)
		if out.err != nil {
			allSucceeded = false
		} else if cfg.Operation == adapter.OperationDecodeLedgerOperations {
			succeededOps = append(succeededOps, evidence.AdapterOperationProjectionInput{
				AdapterID:  id,
				Projection: out.opsProj,
			})
		} else {
			succeededV1 = append(succeededV1, evidence.AdapterProjectionInput{
				AdapterID:  id,
				Projection: out.sharedProj,
			})
		}
	}

	var (
		status string
		fields []evidence.MultiFieldComparison
		diffs  []evidence.MultiDiscrepancy
	)
	if cfg.Operation == adapter.OperationDecodeLedgerOperations {
		if allSucceeded {
			var cmpErr error
			status, fields, diffs, cmpErr = evidence.CompareOperationProjectionsMulti(succeededOps)
			if cmpErr != nil {
				return nil, exitInternalError, &workerError{
					ExitCode: exitInternalError,
					Code:     "comparison_failed",
					Message:  "failed to compare ops-1 adapter projections",
					Cause:    cmpErr,
				}
			}
		} else {
			status = evidence.ComparisonStatusFailed
			if len(succeededOps) >= evidence.MinComparisonAdapters {
				_, fields, diffs, _ = evidence.CompareOperationProjectionsMulti(succeededOps)
			} else {
				vals := make(map[string]any, len(outcomes))
				for _, o := range outcomes {
					vals[o.runRef.AdapterID] = o.opsProj
				}
				fields = []evidence.MultiFieldComparison{
					{Path: "$", Status: evidence.FieldUnavailable, Values: vals},
				}
				diffs = []evidence.MultiDiscrepancy{}
			}
		}
	} else {
		if allSucceeded {
			var cmpErr error
			status, fields, diffs, cmpErr = evidence.CompareProjectionsMulti(succeededV1)
			if cmpErr != nil {
				return nil, exitInternalError, &workerError{
					ExitCode: exitInternalError,
					Code:     "comparison_failed",
					Message:  "failed to compare adapter projections",
					Cause:    cmpErr,
				}
			}
		} else {
			status = evidence.ComparisonStatusFailed
			if len(succeededV1) >= evidence.MinComparisonAdapters {
				_, fields, diffs, _ = evidence.CompareProjectionsMulti(succeededV1)
			} else {
				vals := make(map[string]any, len(outcomes))
				for _, o := range outcomes {
					vals[o.runRef.AdapterID] = o.sharedProj
				}
				fields = []evidence.MultiFieldComparison{
					{Path: "$", Status: evidence.FieldUnavailable, Values: vals},
				}
				diffs = []evidence.MultiDiscrepancy{}
			}
		}
	}

	cmpCtx := &evidence.ComparisonContext{
		Operation:         adapter.OperationDecodeLedgerMeta,
		ProjectionVersion: adapter.ProjectionVersion,
	}
	limitations := []string{
		"cross-SDK comparison evaluates LedgerSemanticProjection v1 fields; non-projected raw XDR fields are outside v1 projection scope",
	}
	if cfg.Operation == adapter.OperationDecodeLedgerOperations {
		cmpCtx = &evidence.ComparisonContext{
			Operation:         adapter.OperationDecodeLedgerOperations,
			ProjectionVersion: adapter.OperationProjectionVersion,
		}
		limitations = []string{
			"cross-SDK comparison evaluates OperationSemanticProjection (ops-1) fields via operation decode_ledger_operations; non-projected raw XDR fields are outside ops-1 scope",
		}
	}

	report := &evidence.ComparisonReportV2{
		SchemaVersion:     evidence.ComparisonSchemaVersionV2,
		ComparisonID:      comparisonID,
		CaseID:            domainCase.CaseID,
		Classification:    domainCase.Classification,
		CreatedAt:         time.Now().UTC().Format(time.RFC3339Nano),
		Status:            status,
		ComparisonContext: cmpCtx,
		Input: evidence.ComparisonInput{
			SHA256:     verifiedInput.SHA256(),
			ByteLength: verifiedInput.ByteLength(),
			Format:     domainCase.Input.Format,
			ObjectPath: domainCase.Input.ObjectPath,
		},
		Runs:             runRefs,
		FieldComparisons: fields,
		Discrepancies:    diffs,
		Limitations:      limitations,
	}

	cmpWrite, writeErr := evidence.WriteComparisonReportV2(cfg.OutputDir, report)
	if writeErr != nil {
		if errors.Is(writeErr, reportsafety.ErrUnsafeReportContent) {
			return nil, exitInputError, &workerError{
				ExitCode: exitInputError,
				Code:     "unsafe_report_content",
				Message:  "comparison report rejected due to disallowed sensitive content",
				Cause:    writeErr,
			}
		}
		return nil, exitInternalError, &workerError{
			ExitCode: exitInternalError,
			Code:     "comparison_report_failed",
			Message:  "failed to write comparison report",
			Cause:    writeErr,
		}
	}

	cmpExit := exitOK
	switch status {
	case evidence.ComparisonStatusMatch:
		cmpExit = exitOK
	case evidence.ComparisonStatusMismatch:
		cmpExit = exitAssertionFailure
	case evidence.ComparisonStatusInconclusive:
		cmpExit = exitInconclusive
	case evidence.ComparisonStatusFailed:
		if errors.Is(ctx.Err(), context.Canceled) {
			cmpExit = exitCancelled
		} else {
			cmpExit = exitAdapterError
		}
	default:
		cmpExit = exitInternalError
	}

	logger.InfoContext(ctx, "workbench-worker compare completed",
		"comparison_id", comparisonID,
		"case_id", domainCase.CaseID,
		"status", status,
		"discrepancies", len(diffs),
		"exit_code", cmpExit,
	)
	return cmpWrite.JSONBytes, cmpExit, nil
}

type compareAdapterOutcome struct {
	runRef     evidence.ComparisonRunRef
	sharedProj *adapter.LedgerSemanticProjection
	opsProj    *adapter.OperationSemanticProjection
	err        error
}

func runSingleAdapterForCompare(
	ctx context.Context,
	cfg runConfig,
	reg *adapter.Registry,
	runner *adapter.ProcessRunner,
	adapterID string,
	domainCase *domain.Case,
	verifiedInput *localfile.VerifiedInput,
) compareAdapterOutcome {
	spec, err := reg.Lookup(adapterID)
	if err != nil {
		errCode := "unknown_adapter"
		return compareAdapterOutcome{
			runRef: evidence.ComparisonRunRef{
				AdapterID: adapterID,
				RunState:  domain.RunStateFailed,
				ErrorCode: &errCode,
			},
			err: err,
		}
	}

	runID, err := generateRunID()
	if err != nil {
		errCode := "run_id_generation_failed"
		return compareAdapterOutcome{
			runRef: evidence.ComparisonRunRef{
				AdapterID:      spec.ID,
				AdapterVersion: spec.Version,
				SDKVersion:     spec.SDKVersion,
				RunState:       domain.RunStateFailed,
				ErrorCode:      &errCode,
			},
			err: err,
		}
	}

	startedAt := time.Now().UTC()
	run := &domain.Run{
		RunID:     runID,
		CaseID:    domainCase.CaseID,
		AdapterID: spec.ID,
		State:     domain.RunStateProcessing,
		StartedAt: startedAt,
	}
	target := adapter.RequestTarget{
		AdapterID:      spec.ID,
		AdapterVersion: spec.Version,
		SDKVersion:     spec.SDKVersion,
	}

	recordFailure := func(adapterOut *adapter.RunOutput, errCode, msg string, cause error) compareAdapterOutcome {
		completedAt := time.Now().UTC()
		if completedAt.Before(startedAt) {
			completedAt = startedAt
		}
		if errors.Is(cause, adapter.ErrAdapterCancelled) || errors.Is(ctx.Err(), context.Canceled) {
			run.State = domain.RunStateCancelled
		} else {
			run.State = domain.RunStateFailed
		}
		run.Outcome = nil
		run.CompletedAt = &completedAt

		var manifestSHA *string
		if writeRes, _, persistErr := persistBundleAndReports(cfg.OutputDir, evidence.BuildInput{
			Case:                    domainCase,
			Run:                     run,
			VerifiedInput:           verifiedInput,
			AdapterTarget:           target,
			AdapterOutput:           adapterOut,
			SupportedAssertionKinds: spec.SupportedAssertions,
			Worker:                  workerBuildMetadata(),
		}); persistErr == nil && writeRes != nil {
			sha := writeRes.ManifestSHA256
			manifestSHA = &sha
		}

		var execStatus, decodeStatus *string
		if adapterOut != nil && adapterOut.Result != nil {
			es := adapterOut.Result.Execution.Status
			execStatus = &es
			if adapterOut.Result.Decode.Status != "" {
				ds := adapterOut.Result.Decode.Status
				decodeStatus = &ds
			}
		}

		codeCopy := errCode
		return compareAdapterOutcome{
			runRef: evidence.ComparisonRunRef{
				AdapterID:            spec.ID,
				AdapterVersion:       spec.Version,
				SDKVersion:           spec.SDKVersion,
				RunID:                runID,
				RunState:             run.State,
				RunOutcome:           run.Outcome,
				ExecutionStatus:      execStatus,
				DecodeStatus:         decodeStatus,
				BundleManifestSHA256: manifestSHA,
				ErrorCode:            &codeCopy,
			},
			err: fmt.Errorf("%s: %w", msg, cause),
		}
	}

	adapterOut, runErr := runner.Run(ctx, adapter.RunParams{
		RunID:       runID,
		CaseID:      domainCase.CaseID,
		Operation:   cfg.Operation,
		InputFormat: domainCase.Input.Format,
		Target:      target,
		Limits: adapter.RequestLimits{
			TimeoutMs:      cfg.TimeoutMs,
			MaxInputBytes:  cfg.MaxInputBytes,
			MaxOutputBytes: cfg.MaxOutputBytes,
		},
	}, verifiedInput)
	if runErr != nil {
		errCode := "adapter_execution_failed"
		if errors.Is(runErr, adapter.ErrAdapterCancelled) || errors.Is(ctx.Err(), context.Canceled) {
			errCode = "run_cancelled"
		}
		return recordFailure(nil, errCode, "adapter execution failed", runErr)
	}

	if adapterOut.Result.Execution.Status != adapter.ExecutionStatusCompleted || adapterOut.ActualExitCode != 0 {
		return recordFailure(
			adapterOut,
			"adapter_decode_failed",
			fmt.Sprintf("adapter reported execution status %q (exit code %d)", adapterOut.Result.Execution.Status, adapterOut.ActualExitCode),
			errors.New("adapter execution did not complete successfully"),
		)
	}

	var (
		sharedProj *adapter.LedgerSemanticProjection
		opsProj    *adapter.OperationSemanticProjection
		domainProj *domain.SemanticProjection
		projSHA    *string
	)
	if adapterOut.Result.SemanticProjection != nil {
		sharedProj, opsProj, domainProj, projSHA, err = parseAndMapProjection(cfg.Operation, *adapterOut.Result.SemanticProjection, true)
		if err != nil {
			return recordFailure(adapterOut, "invalid_semantic_projection", "failed to decode or map adapter semantic_projection", err)
		}
	}

	run.State = domain.RunStateAsserting
	projRefSuffix := "v1"
	if cfg.Operation == adapter.OperationDecodeLedgerOperations {
		projRefSuffix = "ops-1"
	}
	evidenceRefs := []string{
		"logical://input/sha256/" + verifiedInput.SHA256(),
		fmt.Sprintf("logical://adapter/%s/semantic-projection/%s", spec.ID, projRefSuffix),
	}
	eval, err := assertion.Evaluate(domainCase.Expectations, assertion.EvaluationInput{
		Projection:          domainProj,
		VerifiedInputSHA256: verifiedInput.SHA256(),
		SupportedKinds:      spec.SupportedAssertions,
		EvidenceRefs:        evidenceRefs,
	})
	if err != nil {
		return recordFailure(adapterOut, "assertion_evaluation_failed", "assertion evaluation failed", err)
	}

	completedAt := time.Now().UTC()
	if completedAt.Before(startedAt) {
		completedAt = startedAt
	}
	outcome := eval.Outcome
	run.State = domain.RunStateCompleted
	run.Outcome = &outcome
	run.CompletedAt = &completedAt

	writeRes, _, err := persistBundleAndReports(cfg.OutputDir, evidence.BuildInput{
		Case:                    domainCase,
		Run:                     run,
		VerifiedInput:           verifiedInput,
		AdapterTarget:           target,
		AdapterOutput:           adapterOut,
		Assertions:              eval.Results,
		SupportedAssertionKinds: spec.SupportedAssertions,
		Worker:                  workerBuildMetadata(),
		Operation:               cfg.Operation,
	})
	if err != nil {
		return recordFailure(adapterOut, "evidence_or_report_failed", "failed to persist evidence bundle", err)
	}

	execStatus := adapterOut.Result.Execution.Status
	var decodeStatus *string
	if adapterOut.Result.Decode.Status != "" {
		ds := adapterOut.Result.Decode.Status
		decodeStatus = &ds
	}
	manifestSHA := writeRes.ManifestSHA256

	return compareAdapterOutcome{
		runRef: evidence.ComparisonRunRef{
			AdapterID:            spec.ID,
			AdapterVersion:       spec.Version,
			SDKVersion:           spec.SDKVersion,
			RunID:                runID,
			RunState:             run.State,
			RunOutcome:           run.Outcome,
			ExecutionStatus:      &execStatus,
			DecodeStatus:         decodeStatus,
			ProjectionSHA256:     projSHA,
			BundleManifestSHA256: &manifestSHA,
		},
		sharedProj: sharedProj,
		opsProj:    opsProj,
	}
}

func loadAndVerifyCaseAndInput(cfg runConfig, run *domain.Run) (*domain.Case, *localfile.Store, *localfile.VerifiedInput, int, error) {
	// Verify output-dir exists and is a directory before doing work.
	outInfo, err := os.Stat(cfg.OutputDir)
	if err != nil {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "output_dir_unavailable",
			Message:  "output directory does not exist or cannot be accessed",
			Cause:    err,
		}
	}
	if !outInfo.IsDir() {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "output_dir_not_directory",
			Message:  "output-dir path must be a directory",
		}
	}

	if run != nil {
		run.State = domain.RunStateFetching
	}
	manifestBytes, err := readBoundedRegularFile(cfg.ManifestPath, evidence.MaxManifestBytes)
	if err != nil {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "manifest_load_failed",
			Message:  "failed to load bounded corpus manifest",
			Cause:    err,
		}
	}

	if err := reportsafety.ValidateJSON(manifestBytes); err != nil {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "unsafe_manifest_content",
			Message:  "corpus manifest contains invalid JSON or disallowed sensitive content",
			Cause:    err,
		}
	}

	domainCase, _, err := corpus.ValidateManifestBytes(manifestBytes)
	if err != nil {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "manifest_validation_failed",
			Message:  "corpus manifest validation failed",
			Cause:    err,
		}
	}
	if run != nil {
		run.CaseID = domainCase.CaseID
	}

	if err := corpus.ValidateObjectPath(cfg.InputObject); err != nil {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "invalid_input_path",
			Message:  "input object path is invalid",
			Cause:    err,
		}
	}
	if cfg.InputObject != domainCase.Input.ObjectPath {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "input_path_mismatch",
			Message:  "supplied --input does not match manifest input.object_path",
		}
	}
	if domainCase.Input.Format != adapter.InputFormatLedgerCloseMeta {
		return nil, nil, nil, exitAdapterError, &workerError{
			ExitCode: exitAdapterError,
			Code:     "unsupported_input_format",
			Message:  fmt.Sprintf("unsupported input format %q", domainCase.Input.Format),
		}
	}

	if run != nil {
		run.State = domain.RunStateVerifyingInput
	}
	store, err := localfile.NewStore(localfile.Config{
		RootDir:  cfg.InputRoot,
		MaxBytes: cfg.MaxInputBytes,
	})
	if err != nil {
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "input_store_init_failed",
			Message:  "failed to initialize local corpus input store",
			Cause:    err,
		}
	}

	verifiedInput, err := store.LoadAndVerifyInput(domainCase.Input)
	if err != nil {
		_ = store.Close()
		return nil, nil, nil, exitInputError, &workerError{
			ExitCode: exitInputError,
			Code:     "input_verification_failed",
			Message:  "corpus input integrity verification failed",
			Cause:    err,
		}
	}
	return domainCase, store, verifiedInput, exitOK, nil
}

func resolveCompareAdapters(raw string) ([]string, string, int, error) {
	if strings.TrimSpace(raw) == "" {
		return []string{
			adapter.AdapterIDGoIngest,
			adapter.AdapterIDJSXDR,
			adapter.AdapterIDRustXDR,
		}, "", exitOK, nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		id := strings.TrimSpace(p)
		if id == "" {
			return nil, "invalid_adapters", exitUsageError, fmt.Errorf("--adapters must not contain empty adapter IDs")
		}
		if id != adapter.AdapterIDGoIngest && id != adapter.AdapterIDJSXDR && id != adapter.AdapterIDRustXDR {
			return nil, "unknown_adapter", exitAdapterError, fmt.Errorf("unsupported adapter ID %q", id)
		}
		if _, dup := seen[id]; dup {
			return nil, "duplicate_adapter", exitUsageError, fmt.Errorf("duplicate adapter ID %q in --adapters", id)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) < evidence.MinComparisonAdapters || len(ids) > evidence.MaxComparisonAdapters {
		return nil, "invalid_adapter_count", exitUsageError, fmt.Errorf(
			"--adapters requires between %d and %d adapters (got %d)",
			evidence.MinComparisonAdapters, evidence.MaxComparisonAdapters, len(ids))
	}
	return ids, "", exitOK, nil
}

func buildProductionRegistry(cfg runConfig, requireJS, requireRust bool) (*adapter.Registry, error) {
	adapterBin := cfg.adapterBinaryPath
	if adapterBin == "" {
		var err error
		adapterBin, err = resolveCoLocatedAdapterBinary()
		if err != nil {
			return nil, fmt.Errorf("locate go-ingest-adapter binary: %w", err)
		}
	}

	regCfg := adapter.ProductionRegistryConfig{
		GoIngestBinaryPath: adapterBin,
		GoIngestVersion:    adapter.DefaultGoAdapterVersion,
		GoSDKVersion:       adapter.PinnedGoSDKVersion,
	}

	if requireJS {
		nodeBin := cfg.nodeBinaryPath
		if nodeBin == "" {
			var err error
			nodeBin, err = exec.LookPath("node")
			if err != nil {
				return nil, fmt.Errorf("locate node executable: %w", err)
			}
		}
		jsScript := cfg.jsAdapterScriptPath
		if jsScript == "" {
			var err error
			jsScript, err = resolveJSXDRScriptPath()
			if err != nil {
				return nil, fmt.Errorf("locate js-xdr-adapter script: %w", err)
			}
		}
		regCfg.NodeBinaryPath = nodeBin
		regCfg.JSXDRScriptPath = jsScript
		regCfg.JSXDRVersion = adapter.DefaultJSAdapterVersion
		regCfg.JSSDKVersion = adapter.PinnedJSSDKVersion
	}

	if requireRust {
		rustBin := cfg.rustBinaryPath
		if rustBin == "" {
			var err error
			rustBin, err = resolveCoLocatedRustAdapterBinary()
			if err != nil {
				return nil, fmt.Errorf("locate rust-xdr-adapter binary: %w", err)
			}
		}
		regCfg.RustXDRBinaryPath = rustBin
		regCfg.RustXDRVersion = adapter.DefaultRustAdapterVersion
		regCfg.RustSDKVersion = adapter.PinnedRustSDKVersion
	}

	return adapter.NewProductionRegistry(regCfg)
}

func resolveJSXDRScriptPath() (string, error) {
	return resolveRepoRelativeFile(filepath.Join("adapters", "js-xdr-adapter", "src", "index.js"))
}

func resolveCoLocatedRustAdapterBinary() (string, error) {
	binName := "rust-xdr-adapter"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	if exePath, err := os.Executable(); err == nil {
		coLocated := filepath.Join(filepath.Dir(exePath), binName)
		if info, err := os.Stat(coLocated); err == nil && info.Mode().IsRegular() {
			return coLocated, nil
		}
	}
	if relPath, err := resolveRepoRelativeFile(filepath.Join("adapters", "rust-xdr-adapter", "target", "release", binName)); err == nil {
		return relPath, nil
	}
	return resolveRepoRelativeFile(filepath.Join("adapters", "rust-xdr-adapter", "target", "debug", binName))
}

func resolveRepoRelativeFile(rel string) (string, error) {
	var startDirs []string
	if exePath, err := os.Executable(); err == nil {
		startDirs = append(startDirs, filepath.Dir(exePath))
	}
	if wd, err := os.Getwd(); err == nil {
		startDirs = append(startDirs, wd)
	}
	for _, start := range startDirs {
		dir := filepath.Clean(start)
		for {
			candidate := filepath.Join(dir, rel)
			if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
				return candidate, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", fmt.Errorf("unable to locate %s from executable or working directory", rel)
}

func failAndPersistEvidence(
	outputDir string,
	domainCase *domain.Case,
	run *domain.Run,
	startedAt time.Time,
	verifiedInput *localfile.VerifiedInput,
	target adapter.RequestTarget,
	adapterOut *adapter.RunOutput,
	supportedKinds []domain.AssertionKind,
	exitCode int,
	errCode string,
	persistFailCode string,
	errMessage string,
	cause error,
) ([]byte, int, error) {
	completedAt := time.Now().UTC()
	if completedAt.Before(startedAt) {
		completedAt = startedAt
	}
	if run.State != domain.RunStateCancelled {
		run.State = domain.RunStateFailed
	}
	run.Outcome = nil
	run.CompletedAt = &completedAt

	if _, _, persistErr := persistBundleAndReports(outputDir, evidence.BuildInput{
		Case:                    domainCase,
		Run:                     run,
		VerifiedInput:           verifiedInput,
		AdapterTarget:           target,
		AdapterOutput:           adapterOut,
		SupportedAssertionKinds: supportedKinds,
		Worker:                  workerBuildMetadata(),
	}); persistErr != nil {
		combinedCause := persistErr
		if cause != nil {
			combinedCause = errors.Join(cause, persistErr)
		}
		if errors.Is(persistErr, reportsafety.ErrUnsafeReportContent) {
			return nil, exitInputError, &workerError{
				ExitCode: exitInputError,
				Code:     "unsafe_report_content",
				Message:  errMessage + " and failure evidence was rejected due to disallowed sensitive content",
				Cause:    combinedCause,
			}
		}
		return nil, exitCode, &workerError{
			ExitCode: exitCode,
			Code:     persistFailCode,
			Message:  errMessage + " and failure evidence could not be persisted",
			Cause:    combinedCause,
		}
	}

	return nil, exitCode, &workerError{
		ExitCode: exitCode,
		Code:     errCode,
		Message:  errMessage,
		Cause:    cause,
	}
}

func persistBundleAndReports(outputDir string, input evidence.BuildInput) (*evidence.WriteResult, []byte, error) {
	writeRes, err := evidence.WriteBundle(outputDir, input)
	if err != nil {
		return nil, nil, err
	}

	jsonBytes, err := reporting.RenderJSON(writeRes.Manifest)
	if err != nil {
		return nil, nil, fmt.Errorf("render JSON report: %w", err)
	}
	mdBytes, err := reporting.RenderMarkdown(writeRes.Manifest)
	if err != nil {
		return nil, nil, fmt.Errorf("render Markdown report: %w", err)
	}

	outRoot, err := os.OpenRoot(filepath.Clean(outputDir))
	if err != nil {
		return nil, nil, fmt.Errorf("open output directory: %w", err)
	}
	defer outRoot.Close()

	jsonName := writeRes.Manifest.RunID + ".json"
	mdName := writeRes.Manifest.RunID + ".md"

	if err := writeExclusiveReport(outRoot, jsonName, jsonBytes); err != nil {
		return nil, nil, err
	}
	if err := writeExclusiveReport(outRoot, mdName, mdBytes); err != nil {
		_ = outRoot.Remove(jsonName)
		return nil, nil, err
	}

	return writeRes, jsonBytes, nil
}

func writeExclusiveReport(outRoot *os.Root, name string, data []byte) error {
	f, err := outRoot.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o400)
	if err != nil {
		return fmt.Errorf("create report %q: %w", name, err)
	}
	written := 0
	for written < len(data) {
		n, wErr := f.Write(data[written:])
		written += n
		if wErr != nil {
			_ = f.Close()
			_ = outRoot.Remove(name)
			return fmt.Errorf("write report %q: %w", name, wErr)
		}
		if n == 0 {
			_ = f.Close()
			_ = outRoot.Remove(name)
			return fmt.Errorf("write report %q: %w", name, io.ErrShortWrite)
		}
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = outRoot.Remove(name)
		return fmt.Errorf("sync report %q: %w", name, err)
	}
	if err := f.Close(); err != nil {
		_ = outRoot.Remove(name)
		return fmt.Errorf("close report %q: %w", name, err)
	}
	return nil
}

func outcomeToExitCode(outcome domain.RunOutcome) int {
	switch outcome {
	case domain.RunOutcomePass:
		return exitOK
	case domain.RunOutcomeRegression:
		return exitAssertionFailure
	case domain.RunOutcomeInconclusive:
		return exitInconclusive
	case domain.RunOutcomeNotApplicable:
		return exitNotApplicable
	default:
		return exitInternalError
	}
}

func validateRunConfig(cfg *runConfig) error {
	if strings.TrimSpace(cfg.ManifestPath) == "" {
		return &workerError{ExitCode: exitUsageError, Code: "missing_flag", Message: "--manifest is required"}
	}
	if strings.TrimSpace(cfg.InputRoot) == "" {
		return &workerError{ExitCode: exitUsageError, Code: "missing_flag", Message: "--input-root is required"}
	}
	if strings.TrimSpace(cfg.InputObject) == "" {
		return &workerError{ExitCode: exitUsageError, Code: "missing_flag", Message: "--input is required"}
	}
	if strings.TrimSpace(cfg.OutputDir) == "" {
		return &workerError{ExitCode: exitUsageError, Code: "missing_flag", Message: "--output-dir is required"}
	}
	if cfg.TimeoutMs < 1 || cfg.TimeoutMs > adapter.MaxTimeoutMs {
		return &workerError{ExitCode: exitUsageError, Code: "invalid_limit",
			Message: fmt.Sprintf("--timeout-ms must be between 1 and %d", adapter.MaxTimeoutMs)}
	}
	if cfg.MaxInputBytes < 1 || cfg.MaxInputBytes > adapter.MaxInputBytes {
		return &workerError{ExitCode: exitUsageError, Code: "invalid_limit",
			Message: fmt.Sprintf("--max-input-bytes must be between 1 and %d", adapter.MaxInputBytes)}
	}
	if cfg.MaxOutputBytes < 1 || cfg.MaxOutputBytes > adapter.MaxOutputBytes {
		return &workerError{ExitCode: exitUsageError, Code: "invalid_limit",
			Message: fmt.Sprintf("--max-output-bytes must be between 1 and %d", adapter.MaxOutputBytes)}
	}
	op := strings.TrimSpace(cfg.Operation)
	if op == "" {
		cfg.Operation = adapter.OperationDecodeLedgerMeta
	} else if op != adapter.OperationDecodeLedgerMeta && op != adapter.OperationDecodeLedgerOperations {
		return &workerError{
			ExitCode: exitUsageError,
			Code:     "invalid_operation",
			Message:  fmt.Sprintf("unsupported --operation %q (expected %q or %q)", op, adapter.OperationDecodeLedgerMeta, adapter.OperationDecodeLedgerOperations),
		}
	} else {
		cfg.Operation = op
	}
	return nil
}

func parseAndMapProjection(
	operation string,
	raw []byte,
	needHash bool,
) (*adapter.LedgerSemanticProjection, *adapter.OperationSemanticProjection, *domain.SemanticProjection, *string, error) {
	switch operation {
	case adapter.OperationDecodeLedgerOperations:
		opsProj, err := adapter.ParseOperationSemanticProjection(raw)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		var projSHA *string
		if needHash {
			h, err := adapter.CanonicalOperationProjectionHash(opsProj)
			if err != nil {
				return nil, nil, nil, nil, err
			}
			projSHA = &h
		}
		domainProj, err := assertion.OperationProjectionFromShared(opsProj)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		return nil, opsProj, domainProj, projSHA, nil
	default:
		sharedProj, err := adapter.ParseLedgerSemanticProjection(raw)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		var projSHA *string
		if needHash {
			h, err := adapter.CanonicalProjectionHash(sharedProj)
			if err != nil {
				return nil, nil, nil, nil, err
			}
			projSHA = &h
		}
		domainProj, err := assertion.ProjectionFromShared(sharedProj)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		return sharedProj, nil, domainProj, projSHA, nil
	}
}

func generateRunID() (string, error) {
	return generatePrefixedID("run_")
}

func generatePrefixedID(prefix string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(raw[:]), nil
}

func resolveCoLocatedAdapterBinary() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	binName := "go-ingest-adapter"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	return filepath.Join(filepath.Dir(exePath), binName), nil
}

func readBoundedRegularFile(path string, maxBytes int64) ([]byte, error) {
	linfo, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if linfo.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("manifest path must not be a symbolic link")
	}
	if !linfo.Mode().IsRegular() {
		return nil, fmt.Errorf("manifest path is not a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	finfo, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !finfo.Mode().IsRegular() {
		return nil, fmt.Errorf("manifest path is not a regular file")
	}
	if finfo.Size() > maxBytes {
		return nil, fmt.Errorf("manifest size %d bytes exceeds limit of %d bytes", finfo.Size(), maxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("manifest exceeds limit of %d bytes", maxBytes)
	}
	return data, nil
}

func workerBuildMetadata() evidence.WorkerMetadata {
	var commitSHA *string
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && strings.TrimSpace(s.Value) != "" {
				v := strings.TrimSpace(s.Value)
				commitSHA = &v
				break
			}
		}
	}
	return evidence.WorkerMetadata{
		Version:   version,
		CommitSHA: commitSHA,
	}
}
