package waf

import (
	"runtime/debug"

	corazaconf "github.com/corazawaf/coraza-coreruleset/coraza/v3"
	crs "github.com/corazawaf/coraza-coreruleset/crs/v4"
	"github.com/jcchavezs/mergefs"

	"coraza-lab/internal/model"
)

var rootFS = mergefs.Merge(crs.FS, corazaconf.FS)

func Versions() model.Versions {
	versions := model.Versions{Coraza: "unknown", CRS: crs.Version}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/corazawaf/coraza/v3" {
				versions.Coraza = dep.Version
				break
			}
		}
	}
	return versions
}
