package localdata

import (
	"github.com/gsmlg-opt/GaoCloud/vanguard/httpcmd"
)

var (
	ErrInvalidPolicy   = httpcmd.NewError(httpcmd.LocalDataErrCodeStart, "policy data isn't valid")
	ErrDuplicatePolicy = httpcmd.NewError(httpcmd.LocalDataErrCodeStart+1, "duplicate policy")
)
