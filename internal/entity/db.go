package entity

import (
	"context"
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
		dbName = "file::memory:?cache=shared&_busy_timeout=5000&_foreign_keys=on"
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
	} else if err = createStructure(&RawMeterData{}); err != nil {
		return err
	} else if err = createStructure(&HourlyMeterData{}); err != nil {
		return err
	} else if err = createStructure(&WeekdayMeterData{}); err != nil {
		return err
	} else if err = createStructure(&AnalysisRun{}); err != nil {
		return err
	} else if err = createStructure(&AnalysisResult{}); err != nil {
		return err
	} else if err = createStructure(&EnergyPlanReceived{}); err != nil {
		return err
	}
	return populateEnums()
}

func createStructure(table interface{}) error {
	if err := DB().AutoMigrate(table); err != nil {
		emelog.Log.Errorln("create of table failed ", reflect.TypeOf(table).Name())
		emelog.Log.Errorln(err.Error())
		return err
	}
	return nil
}

func populateEnums() (err error) {
	ctx := context.Background()

	count, err := gorm.G[Day](DB()).Count(ctx, "id")
	if count == 0 {
		days := []Day{}
		days = append(days, Day{Model: Model{ID: "SUN"}, DayName: "Sunday"})
		days = append(days, Day{Model: Model{ID: "MON"}, DayName: "Monday"})
		days = append(days, Day{Model: Model{ID: "TUE"}, DayName: "Tuesday"})
		days = append(days, Day{Model: Model{ID: "WED"}, DayName: "Wednesday"})
		days = append(days, Day{Model: Model{ID: "THU"}, DayName: "Thursday"})
		days = append(days, Day{Model: Model{ID: "FRI"}, DayName: "Friday"})
		days = append(days, Day{Model: Model{ID: "SAT"}, DayName: "Saturday"})
		days = append(days, Day{Model: Model{ID: "PUBLIC_HOLIDAYS"}, DayName: "Public Holidays"})

		if err = gorm.G[Day](DB()).CreateInBatches(ctx, &days, 8); err != nil {
			emelog.Log.Error("populateenums: unable to populate Day")
			return
		}
	} else if count != 8 {
		return fmt.Errorf("days table requires 8 records has %d", count)
	}

	count, err = gorm.G[PaymentOption](DB()).Count(ctx, "id")
	if count == 0 {
		paymentOptions := []PaymentOption{}
		paymentOptions = append(paymentOptions, PaymentOption{Model: Model{ID: "PAPER_BILL"}, PaymentOptionName: "Paper Bill"})
		paymentOptions = append(paymentOptions, PaymentOption{Model: Model{ID: "CREDIT_CARD"}, PaymentOptionName: "Credit Card"})
		paymentOptions = append(paymentOptions, PaymentOption{Model: Model{ID: "DIRECT_DEBIT"}, PaymentOptionName: "Direct Debit"})
		paymentOptions = append(paymentOptions, PaymentOption{Model: Model{ID: "BPAY"}, PaymentOptionName: "BPay"})
		paymentOptions = append(paymentOptions, PaymentOption{Model: Model{ID: "OTHER"}, PaymentOptionName: "Other"})

		if err = gorm.G[PaymentOption](DB()).CreateInBatches(ctx, &paymentOptions, 8); err != nil {
			emelog.Log.Error("populateenums: unable to populate PaymentOption")
			return
		}
	} else if count != 5 {
		return fmt.Errorf("payment_options table requires 5 records has %d", count)
	}

	return nil
}

func SetDebug() {
	db = nondebug.Debug()
}

func ClearDebug() {
	db = nondebug
}
