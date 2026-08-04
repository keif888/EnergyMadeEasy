package commands_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/keif888/eme/internal/commands"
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
	var tempFolderName string
	var err error
	if tempFolderName, err = os.MkdirTemp("", "eme-commands-*"); err != nil {
		logger.Log.Errorf("temp folder create failed with %v", err)
		return 1
	}
	defer func() {
		_ = os.RemoveAll(tempFolderName)
	}()
	tempDBName := filepath.Join(tempFolderName, testDBName)

	if err := commands.CopyFile(testDBName, tempDBName, true); err != nil {
		logger.Log.Errorf("test database %s copy to %s failed with %v", testDBName, tempDBName, err)
	}

	if err := entity.Init(tempDBName); err != nil {
		logger.Log.Errorf("Init database failed with %v", err)
		return 1
	}
	if err := entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("Migrate database failed with %v", err)
		return 1
	}
	code = m.Run()
	return
}
