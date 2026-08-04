package commands

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/shopspring/decimal"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LoadNem12File loads a CSV file in  AEMO’s Meter Data Format Specification (NEM12) format.
// nem12 format is:  https://www.aemo.com.au/-/media/files/electricity/nem/retail_and_metering/market_settlement_and_transfer_solutions/2024/mdff-specification-nem12-nem13-v26-clean-final.pdf?rev=c0145cdfe1114a6dad0abad6586c3cf9&sc_lang=en
// prefix, data
// 100,NEM12,date,provider  <-- file header
// 100,NEM12,202612011305,PPPPPPPPP,
// 200,nmi_meterid,nmi_config,nmi_register,nmi_suffix,nmi_data_id,serialnum,measure,interval, <-- meter identifier
// 200,QB00000000,B1E1,B1,B1,,000000000,kWh,5,
// 300, <-- meter data.  Will have a V instead of the A shown if there is to be 400 data events to follow.
// 300,20240625,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,.0008,.003,.001,.0011,.0083,.0048,0,0,.0001,0,0,.0057,.0975,.0001,.0193,.1293,.0357,.0399,.1314,.0821,.1543,.1746,.1615,.1714,.1173,.12,.1081,.1664,.1191,.0537,.1384,.1545,.0053,.0011,.0048,.0051,0,0,0,.0031,.0137,.0502,.0347,.0302,.0458,.0966,.3145,.3146,.2302,.1918,.1779,.2442,.328,.2189,.0623,.0154,.0504,.0483,.0418,.0279,.0185,.1681,.0942,.1118,.1808,.1954,.1757,.1319,.0926,.0484,.0207,.0027,.0009,.007,.0031,.0243,.0422,.0429,.067,.0818,.0955,.0997,.0856,.106,.1088,.087,.0904,.0688,.0602,.0569,.1008,.1125,.1066,.0879,.0895,.0747,.0657,.0485,.0263,.0379,.0219,.0069,.0077,.0013,.0003,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,A,,,20240626030431,
// 400, <-- data events
// 400,1,117,A,,
// 900  end of file indicator - there is no comma, it is just a line with 900 on it
// 100 is always the 1st line of file, and 900 is always the last line of file.
func LoadNem12File(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("loadnem12file: Logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("loadnem12file: Create Database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("loadnem12file: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("loadnem12file: database table migration failed with %v", err)
		return
	}

	if cmd.Bool("replace") {
		rows := 0
		if rows, err = gorm.G[entity.RawMeterData](entity.DB()).Where("record_time IS NOT NULL").Delete(ctx); err != nil {
			logger.Log.Errorf("loadnem12file: failed to delete raw meter data %v", err)
			return
		}
		logger.Log.Infof("loadnem12file: removed %d records due to replace", rows)
	}

	var csvFile *os.File
	if csvFile, err = os.Open(cmd.String("input")); err != nil {
		logger.Log.Errorf("loadnem12file: failed to read file %s with %v", cmd.String("input"), err)
		return
	}
	defer func() {
		_ = csvFile.Close()
	}()

	var csvRecords [][]string
	csvR := csv.NewReader(csvFile)
	csvR.FieldsPerRecord = -1 // This is set so that GO handles the variable number of fields per record.
	if csvRecords, err = csvR.ReadAll(); err != nil {
		logger.Log.Errorf("loadnem12file: failed to read csv content from file %s with %v", cmd.String("input"), err)
		return
	}

	if len(csvRecords) > 2 {
		if csvRecords[len(csvRecords)-1][0] != "900" {
			logger.Log.Errorf("loadnem12file: last line is not formatted correctly.  Expected 900 got %s", strings.Join(csvRecords[len(csvRecords)-1], ","))
			return fmt.Errorf("loadnem12file: last line is not formatted correctly")
		}
	}

	recordsUpserted := 0
	meterType := "e1"
	interval := 5 // Choices are 5, 15 or 30
	upserts := []string{"imported", "exported", "controlled_load"}

	for rowNumber, row := range csvRecords {
		if rowNumber == 0 {
			if row[0] != "100" {
				logger.Log.Errorf("loadnem12file: 100 line on row 0 is not formatted correctly.  Expected 100,... got %s", strings.Join(row, ","))
				return fmt.Errorf("loadnem12file: 100 line on row 0 is not formatted correctly")
			}
			if row[1] != "NEM12" {
				logger.Log.Errorf("loadnem12file: 100 line on row 0 is not formatted correctly.  Expected 100,NEM12,... got %s", strings.Join(row, ","))
				return fmt.Errorf("loadnem12file: 100 line on row 0 is not formatted correctly")
			}
		} else {
			switch row[0] {
			case "200":
				if len(row) != 10 {
					logger.Log.Errorf("loadnem12file: 200 line on row %d is not formatted correctly.  Expected 200,NMI,Config,Register,Suffix,Stream,UoM,Interval,NextRead, got %s", rowNumber, strings.Join(row, ","))
					return fmt.Errorf("loadnem12file: 200 line is not formatted correctly")
				}
				if !strings.Contains("e1e2b1", strings.ToLower(row[4])) {
					logger.Log.Warningf("loadnem12file: 200 line on row %d has Suffix (%s) that is not supported.  Ignoring data for this Suffix.", rowNumber, row[4])
				} else {
					meterType = strings.ToLower(row[4])
				}
				if strings.ToLower(row[7]) != "kwh" {
					logger.Log.Warningf("loadnem12file: 200 line on row %d has Unit of Measure (%s) that is not supported", rowNumber, row[7])
				}
				if interval, err = strconv.Atoi(row[8]); err != nil {
					logger.Log.Errorf("loadnem12file: 200 line on row %d is not formatted correctly, Interval of (%s) was not an integer.  Expected 200,NMI,Config,Register,Suffix,Stream,UoM,Interval,NextRead, got %s", rowNumber, row[8], strings.Join(row, ","))
					return
				}
			case "300":
				var records []entity.RawMeterData
				year, month, day := 0, 0, 0
				if year, err = strconv.Atoi(row[1][:4]); err != nil {
					logger.Log.Errorf("loadnem12file: 300 line on row %d is not formatted correctly, Date was not in correct format.  Expected CCYYMMDD got %s", rowNumber, row[1])
					return
				}
				if month, err = strconv.Atoi(row[1][4:6]); err != nil {
					logger.Log.Errorf("loadnem12file: 300 line on row %d is not formatted correctly, Date was not in correct format.  Expected CCYYMMDD got %s", rowNumber, row[1])
					return
				}
				if day, err = strconv.Atoi(row[1][6:8]); err != nil {
					logger.Log.Errorf("loadnem12file: 300 line on row %d is not formatted correctly, Date was not in correct format.  Expected CCYYMMDD got %s", rowNumber, row[1])
					return
				}
				recordDate := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
				logger.Log.Infof("loadnem12file: Date %s for Row %d", recordDate, rowNumber)
				switch interval {
				case 5:
					records = make([]entity.RawMeterData, 288)
					for i := 2; i < 290; i++ {
						if err = populateDataFromNem12(i, row, rowNumber, meterType, records, recordDate, interval); err != nil {
							return err
						}
					}
				case 15:
					records = make([]entity.RawMeterData, 96)
					for i := 2; i < 98; i++ {
						if err = populateDataFromNem12(i, row, rowNumber, meterType, records, recordDate, interval); err != nil {
							return err
						}
					}
				case 30:
					records = make([]entity.RawMeterData, 48)
					for i := 2; i < 50; i++ {
						if err = populateDataFromNem12(i, row, rowNumber, meterType, records, recordDate, interval); err != nil {
							return err
						}
					}
				}
				switch meterType {
				case "e1":
					upserts = []string{"imported"}
				case "e2":
					upserts = []string{"controlled_load"}
				case "b1":
					upserts = []string{"exported"}
				}
				// Doesn't look like Gorm Generics supports Clauses, as this generated PK errors when the 2nd set of data showed up.
				// if err = gorm.G[entity.RawMeterData](entity.DB().Clauses(clause.OnConflict{
				// 	Columns:   []clause.Column{{Name: "record_time"}},
				// 	DoUpdates: clause.AssignmentColumns(upserts),
				// })).
				// 	CreateInBatches(ctx, &records, 100); err != nil {
				// 	logger.Log.Errorf("loadnem12file: 300 line on row %d failed to upsert.", rowNumber)
				// 	return
				// }
				if err = entity.DB().Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "record_time"}},
					DoUpdates: clause.AssignmentColumns(upserts),
				}).CreateInBatches(&records, 100).Error; err != nil {
					logger.Log.Errorf("loadnem12file: 300 line on row %d failed to upsert.", rowNumber)
					return
				}
				recordsUpserted += len(records)
			case "400":
				logger.Log.Info("loadnem12file: 400 received.  Ignoring...")
			case "900":
				logger.Log.Info("loadnem12file: 900 received.")
			default:
				logger.Log.Warningf("loadnem12file: %s line is not supported. Rejecting row %d", row[0], rowNumber)
			}
		}
	}

	logger.Log.Infof("loadnem12file: upserted %d records to database", recordsUpserted)
	return nil
}

func populateDataFromNem12(i int, row []string, rowNumber int, meterType string, records []entity.RawMeterData, recordDate time.Time, interval int) (err error) {
	j := i - 2
	imp := 0
	exp := 0
	cl := 0
	var value decimal.Decimal
	if value, err = decimal.NewFromString(row[i]); err != nil {
		logger.Log.Errorf("loadnem12file: 300 line on row %d is not formatted correctly, %s could not be converted to decimal", rowNumber, row[i])
		return err
	}
	switch meterType {
	case "e1":
		imp = int(value.Mul(tenthousand).RoundDown(0).IntPart())
	case "e2":
		cl = int(value.Mul(tenthousand).RoundDown(0).IntPart())
	case "b1":
		exp = int(value.Mul(tenthousand).RoundDown(0).IntPart())
	}
	records[j] = entity.RawMeterData{
		RecordTime:     recordDate.Add(time.Minute * time.Duration(interval*j)),
		Imported:       imp,
		Exported:       exp,
		ControlledLoad: cl,
		Interval:       interval,
		Multiplier:     10,
	}
	return nil
}
