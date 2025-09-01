package predicate

import (
	"github.com/gsmlg-opt/GaoCloud/gok8s/event"
)

type Predicate interface {
	IgnoreCreate(event.CreateEvent) bool
	IgnoreDelete(event.DeleteEvent) bool
	IgnoreUpdate(event.UpdateEvent) bool
	IgnoreGeneric(event.GenericEvent) bool
}
