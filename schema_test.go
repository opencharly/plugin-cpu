package cpu

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestCoresAreCounted(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#CpuType.key":   {`"core"`: true, `"thread"`: false},
		"#CpuType.need":  {`{"count":4}`: true, `{}`: false, `{"count":0}`: false, `{"count":4,"size":"1G"}`: false},
		"#CpuType.use":   {`{"count":1}`: true, `{"default":1}`: false},
		"#CpuType.lease": {`true`: true, `false`: false},
	})
}
