package main

import (
	"github.com/gsmlg-opt/GaoCloud/application-operator/pkg/apis/app/v1beta1"
	"github.com/gsmlg-opt/GaoCloud/application-operator/pkg/controller"
	"github.com/gsmlg-opt/GaoCloud/cement/log"
	"github.com/gsmlg-opt/GaoCloud/gok8s/cache"
	"github.com/gsmlg-opt/GaoCloud/gok8s/client"
	"github.com/gsmlg-opt/GaoCloud/gok8s/client/config"
	gok8sctrl "github.com/gsmlg-opt/GaoCloud/gok8s/controller"
	"github.com/gsmlg-opt/GaoCloud/gok8s/predicate"
	"github.com/gsmlg-opt/GaoCloud/gok8s/publisher"
)

func main() {
	log.InitLogger("debug")
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatalf("get config failed: %s", err.Error())
	}

	stop := make(chan struct{})
	defer close(stop)

	c, err := cache.New(cfg, cache.Options{})
	if err != nil {
		log.Fatalf("create cache failed: %s", err.Error())
	}
	go c.Start(stop)

	c.WaitForCacheSync(stop)

	var options client.Options
	options.Scheme = client.GetDefaultScheme()
	appv1beta1.AddToScheme(options.Scheme)
	kubeClient, err := client.New(cfg, options)
	if err != nil {
		log.Fatalf("create k8s client failed: %s", err.Error())
	}

	p, err := publisher.New(cfg, options.Scheme)
	if err != nil {
		log.Fatalf("create event publisher failed: %s", err.Error())
	}

	ctrl := gok8sctrl.New("appController", c, options.Scheme)
	ctrl.Watch(&appv1beta1.Application{})
	m, err := controller.New(c, kubeClient, p.GetEventRecorderFor("applicationoperator"))
	if err != nil {
		log.Fatalf("create application manager failed: %s", err.Error())
	}

	ctrl.Start(stop, m, predicate.NewIgnoreUnchangedUpdate())
}
