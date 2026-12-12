package examples

import "coraza-lab/internal/model"

func Defaults() model.Scenario {
	return model.Scenario{
		Config: model.Config{Mode: "crs", CRSEnabled: true, EngineMode: "On", ParanoiaLevel: 1, InboundThreshold: 5},
		Request: model.Request{
			Method: "GET", URI: "/catalog?category=books", Protocol: "HTTP/1.1",
			ClientIP: "192.0.2.10", ClientPort: 54321, ServerIP: "192.0.2.20", ServerPort: 80,
			Headers: []model.Header{{Name: "Host", Value: "lab.example.test"}, {Name: "Accept", Value: "application/json"}, {Name: "User-Agent", Value: "Coraza-Lab/1.0"}},
			Body:    model.Body{Encoding: "none"},
		},
	}
}

func All() []model.Example {
	regular := Defaults()
	method := Defaults()
	method.Request.Method = "PROPFIND"
	report := Defaults()
	report.Config.EngineMode = "DetectionOnly"
	report.Request.Method = method.Request.Method
	custom := Defaults()
	custom.Config.Mode = "custom"
	custom.Config.CRSEnabled = false
	custom.Config.Directives = `SecRuleEngine On
SecRule REQUEST_HEADERS:X-Lab-Mode "@streq review" "id:10001,phase:1,deny,status:403,log,msg:'Lab header requires review'"
`
	custom.Request.Headers = append(custom.Request.Headers, model.Header{Name: "X-Lab-Mode", Value: "review"})
	jsonBody := Defaults()
	jsonBody.Config.CRSEnabled = false
	jsonBody.Config.Before = `SecRule ARGS:json.status "@streq review" "id:10002,phase:2,deny,status:403,log,msg:'JSON status requires review'"`
	jsonBody.Request.Method = "POST"
	jsonBody.Request.URI = "/orders"
	jsonBody.Request.Headers = append(jsonBody.Request.Headers, model.Header{Name: "Content-Type", Value: "application/json"})
	jsonBody.Request.Body = model.Body{Encoding: "json", Content: `{"status":"review"}`}
	return []model.Example{
		{ID: "allow", Label: "普通 GET 请求", Description: "使用默认 CRS 参数检查正常的目录查询。", Scenario: regular},
		{ID: "method-policy", Label: "CRS 方法策略", Description: "请求方法不在 CRS 默认允许列表中，观察规则命中及入站分数。", Scenario: method},
		{ID: "detect-only", Label: "仅检测，不阻断", Description: "用 DetectionOnly 运行相同的方法策略场景。", Scenario: report},
		{ID: "custom-header", Label: "自定义请求头规则", Description: "使用测试标记触发自定义 Phase 1 规则。", Scenario: custom},
		{ID: "json-body", Label: "JSON 正文规则", Description: "检查 JSON 中的 status 字段，观察 Phase 2 规则事件。", Scenario: jsonBody},
	}
}
