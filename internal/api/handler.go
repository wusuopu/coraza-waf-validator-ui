package api

import (
	"encoding/json"
	"io"
	"net/http"

	"coraza-lab/internal/model"
	"coraza-lab/internal/waf"
	"github.com/gin-gonic/gin"
)

type payload struct {
	Config  model.Config   `json:"config"`
	Request *model.Request `json:"request"`
}

func parse(c *gin.Context) (string, *model.Request, bool) {
	var p payload
	decoder := json.NewDecoder(c.Request.Body)
	if err := decoder.Decode(&p); err != nil {
		badRequest(c, "Invalid JSON input: "+err.Error())
		return "", nil, false
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		badRequest(c, "Expected a single JSON object")
		return "", nil, false
	}
	directives, err := waf.Directives(p.Config)
	if err != nil {
		badRequest(c, err.Error())
		return "", nil, false
	}
	return directives, p.Request, true
}

func validate(c *gin.Context) {
	if directives, _, ok := parse(c); ok {
		respond(c, waf.Validate(directives))
	}
}

func evaluate(c *gin.Context) {
	directives, request, ok := parse(c)
	if !ok {
		return
	}
	if request == nil {
		badRequest(c, "request is required")
		return
	}
	input, err := waf.PrepareRequest(*request)
	if err != nil {
		badRequest(c, err.Error())
		return
	}
	respond(c, waf.Evaluate(directives, input))
}

func badRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": message})
}

func respond(c *gin.Context, report *model.Result) {
	status := http.StatusOK
	if !report.Config.Valid {
		status = http.StatusUnprocessableEntity
	} else if report.Outcome == "error" {
		status = http.StatusInternalServerError
	}
	c.JSON(status, report)
}
