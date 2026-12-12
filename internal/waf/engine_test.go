package waf_test

import (
	"strings"
	"testing"

	"coraza-lab/internal/examples"
	"coraza-lab/internal/model"
	"coraza-lab/internal/waf"
)

func TestExamples(t *testing.T) {
	expected := map[string]struct {
		outcome     string
		matchedRule int
		interrupted int
		phase       int
	}{
		"allow":         {outcome: "allowed"},
		"method-policy": {outcome: "blocked", matchedRule: 911100, interrupted: 949110, phase: 2},
		"detect-only":   {outcome: "detection_only", matchedRule: 911100},
		"custom-header": {outcome: "blocked", matchedRule: 10001, interrupted: 10001, phase: 1},
		"json-body":     {outcome: "blocked", matchedRule: 10002, interrupted: 10002, phase: 2},
	}
	for _, sample := range examples.All() {
		t.Run(sample.ID, func(t *testing.T) {
			t.Parallel()
			want, ok := expected[sample.ID]
			if !ok {
				t.Fatal("example needs an expected result")
			}
			got := evaluate(t, sample.Config, sample.Request)
			if got.Outcome != want.outcome {
				t.Fatalf("outcome = %s, want %s; interruption=%+v; rules=%+v", got.Outcome, want.outcome, got.Interruption, got.Rules)
			}
			if want.matchedRule != 0 && !hasRule(got, want.matchedRule) {
				t.Fatalf("missing rule %d in %+v", want.matchedRule, got.Rules)
			}
			if want.interrupted == 0 && got.Interruption != nil {
				t.Fatalf("unexpected interruption: %+v", got.Interruption)
			}
			if want.interrupted != 0 && (got.Interruption == nil || got.Interruption.RuleID != want.interrupted || got.Interruption.Phase != want.phase || got.Interruption.Status != 403) {
				t.Fatalf("unexpected interruption: %+v", got.Interruption)
			}
			if len(got.Phases) != 5 || got.Phases[2].Status != "skipped" || got.Phases[3].Status != "skipped" || got.Phases[4].Status != "completed" {
				t.Fatalf("unexpected phases: %+v", got.Phases)
			}
			if want.phase == 1 && got.Phases[1].Status != "skipped" {
				t.Fatal("phase 2 ran after phase 1 interrupted")
			}
			if want.matchedRule != 0 && len(got.Logs) == 0 {
				t.Fatal("no diagnostics for matched rule")
			}
			if sample.ID == "method-policy" && (got.Scores == nil || got.Scores.Inbound == nil || *got.Scores.Inbound < 5 || got.Scores.Threshold == nil || *got.Scores.Threshold != 5) {
				t.Fatalf("unexpected CRS scores: %+v", got.Scores)
			}
		})
	}
}

func TestRuleEngineModesWithIncludes(t *testing.T) {
	r := examples.Defaults().Request
	for _, test := range []struct{ directives, mode, outcome string }{
		{"Include @coraza.conf-recommended\nSecAuditEngine Off", "DetectionOnly", "detection_only"},
		{"SecRuleEngine off", "Off", "engine_off"},
		{`SecAction "id:1234,phase:1,pass,nolog,ctl:ruleEngine=DetectionOnly"`, "DetectionOnly", "detection_only"},
	} {
		got := evaluate(t, model.Config{Mode: "custom", Directives: test.directives}, r)
		if got.Outcome != test.outcome || got.EngineMode != test.mode {
			t.Errorf("for %q got %s, mode %s", test.directives, got.Outcome, got.EngineMode)
		}
	}
}

func TestPreservesURIAndRepeatedHeaders(t *testing.T) {
	r := examples.Defaults().Request
	r.URI = "/catalog?title=Blue%20Sky&title=Green"
	r.Headers = append(r.Headers, model.Header{Name: "X-Lab", Value: "first"}, model.Header{Name: "X-Lab", Value: "second"})
	c := model.Config{Mode: "custom", Directives: `SecRule REQUEST_URI_RAW "@streq /catalog?title=Blue%20Sky&title=Green" "id:100,phase:1,pass,log,msg:'raw target'"
SecRule ARGS_GET:title "@streq Blue Sky" "id:101,phase:2,pass,log,msg:'query parsed'"
SecRule &REQUEST_HEADERS:X-Lab "@eq 2" "id:102,phase:1,pass,log,msg:'duplicate header'"
SecRule SERVER_NAME "@streq lab.example.test" "id:103,phase:1,pass,log,msg:'simulated host'"
SecAction "id:104,phase:5,pass,log,msg:'log stage'"
`}
	got := evaluate(t, c, r)
	for _, id := range []int{100, 101, 102, 103, 104} {
		if !hasRule(got, id) {
			t.Errorf("missing rule %d in %+v", id, got.Rules)
		}
	}
}

func TestBodyProcessing(t *testing.T) {
	scenario := examples.Defaults()
	scenario.Config.CRSEnabled = false
	scenario.Request.Method = "POST"
	scenario.Request.Headers = append(scenario.Request.Headers, model.Header{Name: "Content-Type", Value: "application/json"})
	scenario.Request.Body = model.Body{Encoding: "json", Content: `{"status":`}
	if got := evaluate(t, scenario.Config, scenario.Request); got.Outcome != "blocked" || got.Interruption == nil || got.Interruption.Phase != 2 {
		t.Fatalf("malformed JSON was not observed by Coraza: %+v", got)
	}
	scenario.Config = model.Config{Mode: "custom", Directives: `SecRequestBodyAccess On
SecRequestBodyLimit 5
SecRequestBodyLimitAction Reject`}
	// Base64 decoding occurs before Coraza applies its own body settings.
	scenario.Request.Body = model.Body{Encoding: "base64", Content: "YWJjZGVm"}
	if got := evaluate(t, scenario.Config, scenario.Request); got.Interruption == nil || got.Interruption.Status != 413 || got.Interruption.Phase != 2 {
		t.Fatalf("body limit did not interrupt phase 2: %+v", got)
	}
}

func TestConfiguration(t *testing.T) {
	for _, text := range []string{
		"SecNoSuchDirective On", "Include nonexistent.conf",
		`SecAction "id:123,phase:1,pass"
SecAction "id:123,phase:1,pass"`,
	} {
		got := waf.Validate(text)
		if got.Config.Valid || got.Config.Error == "" || got.Config.Directives != text {
			t.Errorf("expected validation error for %q, got %+v", text, got.Config)
		}
	}
	scenario := examples.Defaults()
	scenario.Config.After = "SecRuleRemoveById 911100"
	scenario.Request.Method = "PROPFIND"
	if got := evaluate(t, scenario.Config, scenario.Request); got.Outcome != "allowed" || hasRule(got, 911100) {
		t.Fatalf("post-CRS removal didn't apply: %+v", got)
	}
	scenario.Config = examples.Defaults().Config
	scenario.Config.InboundThreshold = 10
	if got := evaluate(t, scenario.Config, scenario.Request); got.Outcome != "allowed" || !hasRule(got, 911100) || got.Scores == nil || got.Scores.Threshold == nil || *got.Scores.Threshold != 10 {
		t.Fatalf("custom threshold didn't apply: %+v", got)
	}
	if got := waf.Validate(`Include @coraza.conf-recommended
Include @crs-setup.conf.example
Include @owasp_crs/*.conf`); !got.Config.Valid {
		t.Fatalf("custom configuration could not load built-in CRS: %s", got.Config.Error)
	}
	if _, err := waf.Directives(model.Config{Mode: "crs", CRSEnabled: true, EngineMode: "On", ParanoiaLevel: 5}); err == nil || !strings.Contains(err.Error(), "paranoiaLevel") {
		t.Fatalf("expected paranoia level validation, got %v", err)
	}
}

func hasRule(result *model.Result, id int) bool {
	for _, rule := range result.Rules {
		if rule.ID == id {
			return true
		}
	}
	return false
}

func evaluate(t *testing.T, config model.Config, r model.Request) *model.Result {
	t.Helper()
	directives, err := waf.Directives(config)
	if err != nil {
		t.Fatal(err)
	}
	input, err := waf.PrepareRequest(r)
	if err != nil {
		t.Fatal(err)
	}
	result := waf.Evaluate(directives, input)
	if !result.Config.Valid || result.Error != "" {
		t.Fatalf("evaluation failed: config error=%q, execution error=%q", result.Config.Error, result.Error)
	}
	if result.Timing.ExecuteMS == nil || *result.Timing.ExecuteMS < 0 || result.Timing.CompileMS < 0 {
		t.Fatalf("missing timing: %+v", result.Timing)
	}
	return result
}
