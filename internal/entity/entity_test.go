package entity

import (
	"os"
	"testing"

	"github.com/keif888/eme/internal/logger"
)

func TestMain(m *testing.M) {
	result := testMain(m)
	os.Exit(result)
}

func testMain(m *testing.M) (code int) {
	logger.Init("debug")
	code = m.Run()
	return
}
