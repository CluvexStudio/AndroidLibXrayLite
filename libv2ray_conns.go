package libv2ray

import (
	"encoding/json"

	"github.com/xtls/xray-core/app/dispatcher"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/features/routing"
)

func RecentConnections(after int64) string {
	records := dispatcher.RecentConnections(after)
	if len(records) == 0 {
		return ""
	}
	data, err := json.Marshal(records)
	if err != nil {
		return ""
	}
	return string(data)
}

func dispatcherOf(instance *core.Instance) *dispatcher.DefaultDispatcher {
	if instance == nil {
		return nil
	}
	d, _ := instance.GetFeature(routing.DispatcherType()).(*dispatcher.DefaultDispatcher)
	return d
}
