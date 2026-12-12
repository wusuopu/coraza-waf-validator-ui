package waf

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"reflect"
	"strconv"
	"strings"
	"time"

	"coraza-lab/internal/model"
	"github.com/corazawaf/coraza/v3"
	"github.com/corazawaf/coraza/v3/debuglog"
	"github.com/corazawaf/coraza/v3/experimental"
	"github.com/corazawaf/coraza/v3/experimental/plugins/plugintypes"
	"github.com/corazawaf/coraza/v3/types"
)

func Validate(directives string) *model.Result {
	report, engine := compile(directives)
	closeWAF(engine, report)
	return report
}

func Evaluate(directives string, input PreparedRequest) *model.Result {
	report, engine := compile(directives)
	if engine == nil {
		return report
	}
	defer closeWAF(engine, report)

	start := time.Now()
	tx := engine.NewTransaction()
	defer func() {
		if err := tx.Close(); err != nil {
			appendLog(report, "WARN", "close transaction: "+err.Error())
		}
		duration := elapsedMS(start)
		report.Timing.ExecuteMS = &duration
	}()

	r := input.request
	tx.ProcessConnection(r.ClientIP, r.ClientPort, r.ServerIP, r.ServerPort)
	// In the pinned Coraza version ProcessURI also extracts ARGS_GET itself.
	tx.ProcessURI(r.URI, r.Method, r.Protocol)
	firstHost := true
	for _, header := range r.Headers {
		tx.AddRequestHeader(header.Name, header.Value)
		if firstHost && strings.EqualFold(header.Name, "Host") {
			tx.SetServerName(header.Value)
			firstHost = false
		}
	}

	report.Phases = []model.Phase{
		{Phase: 1, Name: "Request headers"},
		{Phase: 2, Name: "Request body"},
		{Phase: 3, Name: "Response headers", Status: "skipped", Reason: "No simulated response"},
		{Phase: 4, Name: "Response body", Status: "skipped", Reason: "No simulated response"},
		{Phase: 5, Name: "Logging"},
	}
	headers, body, logging := &report.Phases[0], &report.Phases[1], &report.Phases[4]
	if tx.IsRuleEngineOff() {
		skip(headers, "SecRuleEngine Off")
	} else {
		start := time.Now()
		finishPhase(report, headers, start, tx.ProcessRequestHeaders(), nil)
	}
	switch {
	case report.Interruption != nil:
		skip(body, "Interrupted in phase 1")
	case tx.IsRuleEngineOff():
		skip(body, "SecRuleEngine Off")
	default:
		start := time.Now()
		it, err := processBody(tx, input.body)
		finishPhase(report, body, start, it, err)
	}

	// The request verdict is final before log-only rules run.
	report.EngineMode = transactionMode(tx)
	report.Scores = scores(tx)
	switch {
	case report.Error != "":
		report.Outcome = "error"
	case report.Interruption != nil:
		report.Outcome = "blocked"
	case tx.IsRuleEngineOff():
		report.Outcome = "engine_off"
	case report.EngineMode == types.RuleEngineDetectionOnly.String():
		report.Outcome = "detection_only"
	default:
		report.Outcome = "allowed"
	}
	logStart := time.Now()
	tx.ProcessLogging()
	if report.EngineMode == types.RuleEngineOff.String() {
		skip(logging, "SecRuleEngine Off; log cleanup still ran")
	} else {
		finishPhase(report, logging, logStart, nil, nil)
	}
	report.Rules = matchedRules(tx, report.Interruption)
	return report
}

func compile(directives string) (*model.Result, coraza.WAF) {
	report := &model.Result{
		Config:   model.ConfigResult{Directives: directives},
		Versions: Versions(),
		Rules:    []model.Rule{},
		Phases:   []model.Phase{},
		Logs:     []model.Log{},
	}
	// Only the tool's default output is captured; a SecDebugLog override keeps
	// Coraza's usual writer behavior.
	capture := new(bytes.Buffer)
	logger := debuglog.DefaultWithPrinterFactory(func(w io.Writer) debuglog.Printer {
		printer := log.New(w, "", log.LstdFlags)
		return func(level debuglog.Level, msg, fields string) {
			if fields != "" {
				msg += " " + fields
			}
			if w == capture {
				appendLog(report, level.String(), msg)
			} else {
				printer.Printf("[%s] %s", level, msg)
			}
		}
	}).WithOutput(capture).WithLevel(debuglog.LevelWarn)
	start := time.Now()
	engine, err := coraza.NewWAF(coraza.NewWAFConfig().
		WithRootFS(rootFS).
		WithDebugLogger(logger).
		WithErrorCallback(func(rule types.MatchedRule) { appendLog(report, "RULE", rule.ErrorLog()) }).
		WithDirectives(directives))
	report.Timing.CompileMS = elapsedMS(start)
	if err != nil {
		report.Config.Error = err.Error()
		return report, nil
	}
	report.Config.Valid = true
	return report, engine
}

func closeWAF(engine coraza.WAF, report *model.Result) {
	if closer, ok := engine.(experimental.WAFCloser); ok {
		if err := closer.Close(); err != nil {
			appendLog(report, "WARN", "close WAF: "+err.Error())
		}
	}
}

func processBody(tx types.Transaction, body []byte) (*types.Interruption, error) {
	if len(body) != 0 && tx.IsRequestBodyAccessible() {
		it, _, err := tx.WriteRequestBody(body)
		if err != nil || it != nil {
			return it, err
		}
		// ProcessPartial can run phase 2 itself on reaching the limit.
		if state, ok := tx.(interface{ LastPhase() types.RulePhase }); ok && state.LastPhase() == types.PhaseRequestBody {
			return nil, nil
		}
	}
	return tx.ProcessRequestBody()
}

func transactionMode(tx types.Transaction) string {
	if tx.IsRuleEngineOff() {
		return types.RuleEngineOff.String()
	}
	// Coraza v3 exposes IsRuleEngineOff, but has no getter distinguishing On
	// from DetectionOnly. Read the field of the pinned SDK without unsafe;
	// leave it unknown if the SDK removes it rather than guessing from text.
	v := reflect.Indirect(reflect.ValueOf(tx))
	if v.IsValid() && v.Kind() == reflect.Struct {
		if mode := v.FieldByName("RuleEngine"); mode.IsValid() && mode.Type() == reflect.TypeFor[types.RuleEngineStatus]() {
			return types.RuleEngineStatus(mode.Int()).String()
		}
	}
	return "unknown"
}

func matchedRules(tx types.Transaction, it *model.Interruption) []model.Rule {
	rules := []model.Rule{}
	for _, hit := range tx.MatchedRules() {
		rule := hit.Rule()
		// Omit silent setup rules. Keep the cause of an actual interruption,
		// even if its author explicitly disabled logging.
		if loggable, ok := hit.(interface{ Log() bool }); ok && !loggable.Log() && hit.Message() == "" && (it == nil || it.RuleID != rule.ID()) {
			continue
		}
		matches := []model.Match{}
		for _, m := range hit.MatchedDatas() {
			matches = append(matches, model.Match{Variable: m.Variable().Name(), Key: m.Key(), Value: m.Value(), ChainLevel: m.ChainLevel()})
		}
		severity := ""
		if rule.Severity() != types.RuleSeverityUnset {
			severity = rule.Severity().String()
		}
		rules = append(rules, model.Rule{
			ID: rule.ID(), Phase: int(rule.Phase()), Message: hit.Message(),
			Tags: append([]string{}, rule.Tags()...), Severity: severity,
			File: rule.File(), Line: rule.Line(), Matches: matches,
		})
	}
	return rules
}

func scores(tx types.Transaction) *model.Scores {
	state, ok := tx.(plugintypes.TransactionState)
	if !ok {
		return nil
	}
	vars := state.Variables().TX()
	readInt := func(key string) *int {
		if values := vars.Get(key); len(values) > 0 {
			if n, err := strconv.Atoi(values[0]); err == nil {
				return &n
			}
		}
		return nil
	}
	out := &model.Scores{
		Inbound:   readInt("blocking_inbound_anomaly_score"),
		Threshold: readInt("inbound_anomaly_score_threshold"),
	}
	if out.Inbound == nil && out.Threshold == nil {
		return nil
	}
	return out
}

func skip(p *model.Phase, reason string) { p.Status, p.Reason = "skipped", reason }

func elapsedMS(start time.Time) float64 {
	return float64(time.Since(start)) / float64(time.Millisecond)
}

func appendLog(report *model.Result, level, message string) {
	report.Logs = append(report.Logs, model.Log{Level: level, Message: message})
}

func finishPhase(report *model.Result, p *model.Phase, start time.Time, it *types.Interruption, err error) {
	duration := elapsedMS(start)
	p.DurationMS = &duration
	switch {
	case err != nil:
		p.Status = "error"
		p.Reason = err.Error()
		report.Error = fmt.Sprintf("phase %d: %v", p.Phase, err)
	case it != nil:
		p.Status = "interrupted"
		report.Interruption = &model.Interruption{
			Phase: p.Phase, RuleID: it.RuleID, Status: it.Status, Action: it.Action, Data: it.Data,
		}
	default:
		p.Status = "completed"
	}
}
