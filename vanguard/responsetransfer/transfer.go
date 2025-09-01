package responsetransfer

import (
	"github.com/gsmlg-opt/GaoCloud/vanguard/config"
	"github.com/gsmlg-opt/GaoCloud/vanguard/core"
	"github.com/gsmlg-opt/GaoCloud/vanguard/responsetransfer/aaaafilter"
	"github.com/gsmlg-opt/GaoCloud/vanguard/responsetransfer/hijack"
	"github.com/gsmlg-opt/GaoCloud/vanguard/responsetransfer/sortlist"
)

const (
	AAAAFilter string = "aaaa_filter"
	Hijack     string = "hijack"
	Sortlist   string = "sortlist"
)

type Transfer interface {
	TransferResponse(*core.Client)
}

type transferAdaptor struct {
	core.DefaultHandler
	transfer Transfer
}

func NewAAAAFilter(conf *config.VanguardConf) core.DNSQueryHandler {
	return newAdaptor(aaaafilter.NewAAAAFilter(), conf)
}

func NewHijack(conf *config.VanguardConf) core.DNSQueryHandler {
	return newAdaptor(hijack.NewHijack(), conf)
}

func NewSortList(conf *config.VanguardConf) core.DNSQueryHandler {
	return newAdaptor(sortlist.NewSortList(), conf)
}

func newAdaptor(t Transfer, conf *config.VanguardConf) core.DNSQueryHandler {
	a := &transferAdaptor{
		transfer: t,
	}
	a.ReloadConfig(conf)
	return a
}

func (a *transferAdaptor) ReloadConfig(conf *config.VanguardConf) {
	config.ReloadConfig(a.transfer, conf)
}

func (a *transferAdaptor) HandleQuery(ctx *core.Context) {
	core.PassToNext(a, ctx)

	a.transfer.TransferResponse(&ctx.Client)
}
