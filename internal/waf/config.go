package waf

import (
	"fmt"
	"strings"

	"coraza-lab/internal/model"
	"github.com/corazawaf/coraza/v3/types"
)

func Directives(c model.Config) (string, error) {
	switch c.Mode {
	case "custom":
		return c.Directives, nil
	case "crs":
	default:
		return "", fmt.Errorf("config.mode must be custom or crs")
	}
	mode, err := types.ParseRuleEngineStatus(c.EngineMode)
	if err != nil {
		return "", fmt.Errorf("config.engineMode: %w", err)
	}
	parts := []string{
		"# Coraza recommended settings\nInclude @coraza.conf-recommended\nSecRuleEngine " + mode.String() + "\nSecAuditEngine Off",
	}
	if c.CRSEnabled {
		if c.ParanoiaLevel < 1 || c.ParanoiaLevel > 4 {
			return "", fmt.Errorf("config.paranoiaLevel must be between 1 and 4")
		}
		if c.InboundThreshold <= 0 {
			return "", fmt.Errorf("config.inboundThreshold must be positive")
		}
		parts = append(parts,
			"# CRS setup\nInclude @crs-setup.conf.example",
			fmt.Sprintf(`# CRS parameters
SecAction "id:900000,phase:1,pass,nolog,t:none,setvar:tx.blocking_paranoia_level=%d,setvar:tx.detection_paranoia_level=%d"
SecAction "id:900110,phase:1,pass,nolog,t:none,setvar:tx.inbound_anomaly_score_threshold=%d"`, c.ParanoiaLevel, c.ParanoiaLevel, c.InboundThreshold),
		)
	}
	if c.Before != "" {
		parts = append(parts, "# Before CRS rules\n"+c.Before)
	}
	if c.CRSEnabled {
		parts = append(parts, "# CRS rules\nInclude @owasp_crs/*.conf")
	}
	if c.After != "" {
		parts = append(parts, "# After CRS rules\n"+c.After)
	}
	return strings.Join(parts, "\n\n") + "\n", nil
}
