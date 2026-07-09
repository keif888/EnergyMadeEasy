package commands_test

import (
	"os"
	"testing"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
)

var testDBName string = "test.db"

func TestMain(m *testing.M) {
	result := testMain(m)
	os.Exit(result)
}

func testMain(m *testing.M) (code int) {
	logger.Init("debug")
	entity.Init(testDBName)
	code = m.Run()
	return
}
