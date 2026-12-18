package memstore_test

import (
	"testing"

	"github.com/getcortexlabs/kiln/driver"
	"github.com/getcortexlabs/kiln/drivertest"
	"github.com/getcortexlabs/kiln/memstore"
)

func TestConformance(t *testing.T) {
	drivertest.Run(t, func(*testing.T) driver.Store { return memstore.New() })
}
