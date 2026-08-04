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
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

// LoadConsumptionFile loads a CSV file in consumption format.
// consumption format is:
// row 0  = Date/Time,Energy Produced (Wh),Energy Consumed (Wh),Exported to Grid (Wh),Imported from Grid (Wh)
// row 1+ = MM/DD/YYYY HH:MM,0,0,0,0
// where 0 is a uint
func LoadConsumptionFile(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("loadconsumptionfile: Logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("loadconsumptionfile: Create Database", cmd.String("database"))
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("loadconsumptionfile: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("loadconsumptionfile: database table migration failed with %v", err)
		return
	}

	if cmd.Bool("replace") {
		rows := 0
		if rows, err = gorm.G[entity.RawMeterData](entity.DB()).Where("record_time IS NOT NULL").Delete(ctx); err != nil {
			logger.Log.Errorf("loadconsumptionfile: failed to delete raw meter data %v", err)
			return
		}
		logger.Log.Infof("loadconsumptionfile: removed %d records due to replace", rows)
	}

	var csvFile *os.File
	if csvFile, err = os.Open(cmd.String("input")); err != nil {
		logger.Log.Errorf("loadconsumptionfile: failed to read file %s with %v", cmd.String("input"), err)
		return
	}
	defer func() {
		_ = csvFile.Close()
	}()

	var csvRecords [][]string
	if csvRecords, err = csv.NewReader(csvFile).ReadAll(); err != nil {
		logger.Log.Errorf("loadconsumptionfile: failed to read csv content from file %s with %v", cmd.String("input"), err)
		return
	}

	interval := 30
	if len(csvRecords) > 2 {
		var rec1Time time.Time
		var rec2Time time.Time
		if rec1Time, err = time.Parse("01/02/2006 15:04", csvRecords[1][0]); err != nil { // MM/DD/YYYY HH:MM
			logger.Log.Warnf("loadconsumptionfile: unable to parse %s into time for record %d with error %v", csvRecords[1][0], 1, err)
		} else if rec2Time, err = time.Parse("01/02/2006 15:04", csvRecords[2][0]); err != nil { // MM/DD/YYYY HH:MM
			logger.Log.Warnf("loadconsumptionfile: unable to parse %s into time for record %d with error %v", csvRecords[2][0], 2, err)
		} else {
			interval = int((rec2Time.Sub(rec1Time)).Minutes())
		}
	}

	data := []entity.RawMeterData{}
	errorCount := 0
	maxErrors := cmd.Int("maxerrors")
	for rowNumber, row := range csvRecords {
		if rowNumber == 0 && !cmd.Bool("noheader") {
			// Ignore this record
		} else {
			var recordTime time.Time
			produced := int64(0)
			consumed := int64(0)
			exported := int64(0)
			imported := int64(0)
			if recordTime, err = time.Parse("01/02/2006 15:04", row[0]); err != nil { // MM/DD/YYYY HH:MM
				logger.Log.Warnf("loadconsumptionfile: unable to parse %s into time for record %d with error %v", row[0], rowNumber, err)
				errorCount++
			} else if produced, err = strconv.ParseInt(row[1], 10, 32); err != nil {
				logger.Log.Warnf("loadconsumptionfile: unable to parse %s into int for record %d with error %v", row[1], rowNumber, err)
				errorCount++
			} else if consumed, err = strconv.ParseInt(row[2], 10, 32); err != nil {
				logger.Log.Warnf("loadconsumptionfile: unable to parse %s into int for record %d with error %v", row[2], rowNumber, err)
				errorCount++
			} else if exported, err = strconv.ParseInt(row[3], 10, 32); err != nil {
				logger.Log.Warnf("loadconsumptionfile: unable to parse %s into int for record %d with error %v", row[3], rowNumber, err)
				errorCount++
			} else if imported, err = strconv.ParseInt(row[4], 10, 32); err != nil {
				logger.Log.Warnf("loadconsumptionfile: unable to parse %s into int for record %d with error %v", row[4], rowNumber, err)
				errorCount++
			} else {
				data = append(data, entity.RawMeterData{RecordTime: recordTime, Interval: interval, Consumed: int(consumed), Produced: int(produced), Imported: int(imported), Exported: int(exported), Multiplier: 1})
			}
		}
		if errorCount > maxErrors {
			logger.Log.Error("loadconsumptionfile: to many warnings encountered")
			err = fmt.Errorf("loadconsumptionfile: to many warnings encountered")
			return
		}
	}
	if err = gorm.G[entity.RawMeterData](entity.DB()).CreateInBatches(context.Background(), &data, 100); err != nil {
		logger.Log.Errorf("loadconsumptionfile: failed to write csv content to database with %v", err)
		return
	}

	logger.Log.Infof("loadconsumptionfile: saved %d records to database with %d warnings", len(data), errorCount)
	return nil
}
