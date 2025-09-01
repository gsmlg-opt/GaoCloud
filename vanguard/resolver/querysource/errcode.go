package querysource

import (
	"github.com/gsmlg-opt/GaoCloud/vanguard/httpcmd"
)

var (
	ErrDuplicateQuerySource = httpcmd.NewError(httpcmd.QuerySourceErrCodeStart, "duplicate query source")
	ErrNotExistQuerySource  = httpcmd.NewError(httpcmd.QuerySourceErrCodeStart+1, "unknown query source")
)
