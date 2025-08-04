package timestampprocessor

import (
	"context"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/processor"
	"go.opentelemetry.io/collector/processor/processorhelper"
)

func NewFactory() processor.Factory{
	return processor.NewFactory(
		component.MustNewType("timestampprocessor"),
		createDefaultConfig,
		processor.WithLogs(createLogsProcessor,
		component.StabilityLevelDevelopment),
	)
}

func createLogsProcessor(ctx context.Context, set processor.Settings, cfg component.Config, nextConsumer consumer.Logs) (processor.Logs, error){

	processorConfig := cfg.(*Config)
	lp, err := newTimestampProcessor(set, processorConfig)
	if err !=nil{
		return nil, err
	}

	return processorhelper.NewLogs(
		ctx,
		set,
		cfg,
		nextConsumer,
		lp.processLogs,
		processorhelper.WithStart(lp.Start),
		processorhelper.WithShutdown(lp.Shutdown),
		processorhelper.WithCapabilities(lp.Capabilities()),
	)

}