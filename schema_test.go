package driverapi

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestAnApiIsThatOfADriver(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#DriverApiType.key":  {`"podman"`: true, `"secret_service"`: true, `"/run/podman.sock"`: false},
		"#DriverApiType.need": {`{}`: true, `{"socket":"/run/podman.sock"}`: false, `{"exclusive":true}`: false},
		"#DriverApiType.use":  {`{}`: true, `{"default":"podman"}`: false},
	})
}
