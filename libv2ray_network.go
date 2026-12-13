package libv2ray

import (
	"github.com/xtls/xray-core/proxy/singbox"
)

func NetworkChanged() (told int) {
	defer recoverCall("NetworkChanged", nil, func() { told = 0 })
	return singbox.NetworkChanged()
}
