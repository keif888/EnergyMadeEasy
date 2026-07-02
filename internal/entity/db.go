package entity

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	emelog "github.com/keif888/eme/internal/logger"
	"github.com/libtnb/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	dbName   string
	db       *gorm.DB
	nondebug *gorm.DB
	once     sync.Once
)

// DB returns a gorm db connection, initialised if it hasn't already been done
func DB() *gorm.DB {
	once.Do(openDatabase)
	return db
}

func Init(dbn string) error {
	if dbn == "" {
		return fmt.Errorf("entity: no file name provided for sqlite database")
	}
	dbName = dbn
	once.Do(openDatabase)
	return nil
}

func openDatabase() {
	if dbName == "" {
		dbName = "file::memory:?cache=shared"
	}
	var err error
	newLogger := logger.New(
		emelog.Log, // io writer  log.New(os.Stdout, "\r\n", log.LstdFlags)
		logger.Config{
			SlowThreshold:             time.Second,  // Slow SQL threshold
			LogLevel:                  logger.Error, // Log level
			IgnoreRecordNotFoundError: true,         // Ignore ErrRecordNotFound error for logger
			ParameterizedQueries:      false,        // Don't include params in the SQL log
			Colorful:                  false,        // Disable color
		},
	)
	db, err = gorm.Open(sqlite.Open(dbName), &gorm.Config{Logger: newLogger})
	if err != nil {
		emelog.Log.Errorln(err.Error())
		return
	}
	nondebug = db
}

func MigrateDatabase() (err error) {
	if err = createStructure(&BandedDailySupplyCharge{}); err != nil {
		return err
	} else if err = createStructure(&ControlledLoad{}); err != nil {
		return err
	} else if err = createStructure(&Day{}); err != nil {
		return err
	} else if err = createStructure(&DemandCharge{}); err != nil {
		return err
	} else if err = createStructure(&Discount{}); err != nil {
		return err
	} else if err = createStructure(&Distributor{}); err != nil {
		return err
	} else if err = createStructure(&EligibilityRule{}); err != nil {
		return err
	} else if err = createStructure(&EnergyPlan{}); err != nil {
		return err
	} else if err = createStructure(&EnergyPlanContractFull{}); err != nil {
		return err
	} else if err = createStructure(&EnergyPlanDetail{}); err != nil {
		return err
	} else if err = createStructure(&Fee{}); err != nil {
		return err
	} else if err = createStructure(&GreenPowerCharge{}); err != nil {
		return err
	} else if err = createStructure(&Incentive{}); err != nil {
		return err
	} else if err = createStructure(&MeteringCharge{}); err != nil {
		return err
	} else if err = createStructure(&PaymentOption{}); err != nil {
		return err
	} else if err = createStructure(&PlanDistributor{}); err != nil {
		return err
	} else if err = createStructure(&IncludedPostcode{}); err != nil {
		return err
	} else if err = createStructure(&ExcludedPostcode{}); err != nil {
		return err
	} else if err = createStructure(&Provider{}); err != nil {
		return err
	} else if err = createStructure(&Rate{}); err != nil {
		return err
	} else if err = createStructure(&SingleRate{}); err != nil {
		return err
	} else if err = createStructure(&SolarFeedInTariff{}); err != nil {
		return err
	} else if err = createStructure(&TariffPeriod{}); err != nil {
		return err
	} else if err = createStructure(&Tier{}); err != nil {
		return err
	} else if err = createStructure(&TimeOfUse{}); err != nil {
		return err
	} else if err = createStructure(&TimeOfUseRate{}); err != nil {
		return err
	} else if err = createStructure(&TimeVariation{}); err != nil {
		return err
	} else if err = createStructure(&TimeVaryingTariff{}); err != nil {
		return err
	}
	return nil
}

func createStructure(table interface{}) error {
	if err := DB().AutoMigrate(table); err != nil {
		emelog.Log.Errorln("create of table failed ", reflect.TypeOf(table).Name())
		emelog.Log.Errorln(err.Error())
		return err
	}
	return nil
}

func SetDebug() {
	db = nondebug.Debug()
}

func ClearDebug() {
	db = nondebug
}
