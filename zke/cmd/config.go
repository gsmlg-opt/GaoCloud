package cmd

import (
	"context"
	"io/ioutil"

	"github.com/gsmlg-opt/GaoCloud/zke/core"
	"github.com/gsmlg-opt/GaoCloud/zke/core/pki"
	"github.com/gsmlg-opt/GaoCloud/zke/pkg/log"
	"github.com/gsmlg-opt/GaoCloud/zke/types"

	cementlog "github.com/gsmlg-opt/GaoCloud/cement/log"
	"github.com/urfave/cli"
	"gopkg.in/yaml.v2"
)

func ConfigCommand() cli.Command {
	return cli.Command{
		Name:   "genconfig",
		Usage:  "Generate an empty configuration file",
		Action: generateConfig,
	}
}

func writeConfig(ctx context.Context, cluster *types.ZKEConfig, configFile string) error {
	yamlConfig, err := yaml.Marshal(*cluster)
	if err != nil {
		return err
	}
	log.Debugf(ctx, "Deploying cluster configuration file: %s", configFile)
	return ioutil.WriteFile(configFile, yamlConfig, 0640)
}

func generateConfig(cliCtx *cli.Context) error {
	parentCtx := context.Background()
	logger := cementlog.NewLog4jConsoleLogger(log.LogLevel)
	defer logger.Close()
	ctx, err := log.SetLogger(parentCtx, logger)
	if err != nil {
		return err
	}

	cluster := types.ZKEConfig{}
	cluster.ConfigVersion = core.DefaultConfigVersion
	cluster.Nodes = make([]types.ZKEConfigNode, 1)
	return writeConfig(ctx, &cluster, pki.ClusterConfig)
}
