package viewselector

import (
	"github.com/gsmlg-opt/GaoCloud/vanguard/config"
	"github.com/gsmlg-opt/GaoCloud/vanguard/core"
)

type ViewSelector interface {
	ReloadConfig(*config.VanguardConf)
	ViewForQuery(*core.Client) (string, bool)
	GetViews() []string
}
