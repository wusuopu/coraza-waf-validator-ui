package model

type Config struct {
	Mode             string `json:"mode"`
	Directives       string `json:"directives"`
	CRSEnabled       bool   `json:"crsEnabled"`
	EngineMode       string `json:"engineMode"`
	ParanoiaLevel    int    `json:"paranoiaLevel"`
	InboundThreshold int    `json:"inboundThreshold"`
	Before           string `json:"before"`
	After            string `json:"after"`
}

type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Body struct {
	Encoding string `json:"encoding"`
	Content  string `json:"content"`
}

type Request struct {
	Method     string   `json:"method"`
	URI        string   `json:"uri"`
	Protocol   string   `json:"protocol"`
	ClientIP   string   `json:"clientIp"`
	ClientPort int      `json:"clientPort"`
	ServerIP   string   `json:"serverIp"`
	ServerPort int      `json:"serverPort"`
	Headers    []Header `json:"headers"`
	Body       Body     `json:"body"`
}

type Scenario struct {
	Config  Config  `json:"config"`
	Request Request `json:"request"`
}

type Example struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Scenario
}

type Versions struct {
	Coraza string `json:"coraza"`
	CRS    string `json:"crs"`
}

type ConfigResult struct {
	Valid      bool   `json:"valid"`
	Directives string `json:"directives"`
	Error      string `json:"error,omitempty"`
}

type Interruption struct {
	Phase  int    `json:"phase"`
	RuleID int    `json:"ruleId"`
	Status int    `json:"status"`
	Action string `json:"action"`
	Data   string `json:"data,omitempty"`
}

type Match struct {
	Variable   string `json:"variable"`
	Key        string `json:"key"`
	Value      string `json:"value"`
	ChainLevel int    `json:"chainLevel"`
}

type Rule struct {
	ID       int      `json:"id"`
	Phase    int      `json:"phase"`
	Message  string   `json:"message"`
	Tags     []string `json:"tags"`
	Severity string   `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Matches  []Match  `json:"matches"`
}

type Scores struct {
	Inbound   *int `json:"inbound,omitempty"`
	Threshold *int `json:"threshold,omitempty"`
}

type Phase struct {
	Phase      int      `json:"phase"`
	Name       string   `json:"name"`
	Status     string   `json:"status"`
	DurationMS *float64 `json:"durationMs,omitempty"`
	Reason     string   `json:"reason,omitempty"`
}

type Log struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

type Timing struct {
	CompileMS float64  `json:"compileMs"`
	ExecuteMS *float64 `json:"executeMs,omitempty"`
}

type Result struct {
	Config       ConfigResult  `json:"config"`
	Outcome      string        `json:"outcome,omitempty"`
	EngineMode   string        `json:"engineMode,omitempty"`
	Interruption *Interruption `json:"interruption,omitempty"`
	Rules        []Rule        `json:"rules"`
	Scores       *Scores       `json:"scores,omitempty"`
	Phases       []Phase       `json:"phases"`
	Logs         []Log         `json:"logs"`
	Timing       Timing        `json:"timing"`
	Versions     Versions      `json:"versions"`
	Error        string        `json:"error,omitempty"`
}
