package cmd

import (
	"context"
	"fmt"

	"github.com/gsmlg-opt/GaoCloud/cement/errgroup"
	cementlog "github.com/gsmlg-opt/GaoCloud/cement/log"
	"github.com/gsmlg-opt/GaoCloud/zke/core"
	"github.com/gsmlg-opt/GaoCloud/zke/core/pki"
	"github.com/gsmlg-opt/GaoCloud/zke/pkg/docker"
	"github.com/gsmlg-opt/GaoCloud/zke/pkg/hosts"
	"github.com/gsmlg-opt/GaoCloud/zke/pkg/log"
	"github.com/gsmlg-opt/GaoCloud/zke/types"
	"github.com/urfave/cli"
)

func LoadImageCommand() cli.Command {
	loadImageFlags := []cli.Flag{
		cli.StringSliceFlag{
			Name:  "input-file",
			Usage: "Specify the images tar file, example: --input-file zcloud_images.tar --input-file zke_images.tar",
		},
	}
	return cli.Command{
		Name:   "loadimage",
		Usage:  "load images for the cluster nodes",
		Action: loadImageFromCli,
		Flags:  loadImageFlags,
	}
}

func loadImageFromCli(cliCtx *cli.Context) error {
	imageFilePaths := cliCtx.StringSlice("input-file")

	parentCtx := context.Background()
	logger := cementlog.NewLog4jConsoleLogger(log.LogLevel)
	defer logger.Close()
	ctx, err := log.SetLogger(parentCtx, logger)
	if err != nil {
		return err
	}

	clusterFile, err := resolveClusterFile(pki.ClusterConfig)
	if err != nil {
		return fmt.Errorf("Failed to resolve cluster file: %v", err)
	}

	zkeConfig, err := core.ParseConfig(ctx, clusterFile)
	if err != nil {
		return fmt.Errorf("Failed to parse cluster file: %v", err)
	}

	return LoadImage(ctx, zkeConfig, imageFilePaths)
}

func LoadImage(ctx context.Context, zkeConfig *types.ZKEConfig, imageFilePaths []string) error {
	kubeCluster, err := core.InitClusterObject(ctx, zkeConfig)
	if err != nil {
		return err
	}
	if err := kubeCluster.SetupDialers(ctx, hosts.DialersOptions{}); err != nil {
		return err
	}
	err = kubeCluster.TunnelHosts(ctx)
	if err != nil {
		return err
	}

	for _, imageFilePath := range imageFilePaths {
		log.Infof(ctx, "Starting load [%s]", imageFilePath)

		allHosts := hosts.GetUniqueHostList(kubeCluster.ControlPlaneHosts, kubeCluster.EtcdHosts, kubeCluster.WorkerHosts, kubeCluster.EdgeHosts)

		_, err = errgroup.Batch(allHosts, func(h interface{}) (interface{}, error) {
			runHost := h.(*hosts.Host)
			return nil, docker.LoadImage(ctx, runHost.DClient, runHost.Address, imageFilePath)
		})

		if err != nil {
			return err
		}
	}
	return nil
}
