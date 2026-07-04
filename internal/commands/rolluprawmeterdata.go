package commands

import (
	"context"
	"strings"

	"github.com/keif888/eme/internal/entity"
	"github.com/keif888/eme/internal/logger"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

// RollupRawMeterData rolls the data in the raw meter data up to hourly intervals
func RollupRawMeterData(ctx context.Context, cmd *cli.Command) (err error) {
	logger.Init(cmd.String("loglevel"))
	logger.Log.Infoln("rolluprawmeterdata: logging initiated with level", cmd.String("loglevel"))
	logger.Log.Debugln("rolluprawmeterdata: create database", cmd.String("database"))
	entity.Init(cmd.String("database"))

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: database table migration failed with %v", err)
		return
	}

	rows := 0
	if rows, err = gorm.G[entity.HourlyMeterData](entity.DB()).Where("record_time IS NOT NULL").Delete(ctx); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to delete raw meter data %v", err)
		return
	}
	logger.Log.Infof("rolluprawmeterdata: removed %d records prior to rollup", rows)

	if err = gorm.G[any](entity.DB()).Exec(context.Background(), `INSERT INTO hourly_meter_data (record_time, consumed, produced, demand) SELECT strftime('%F %H:00', record_time), SUM(consumed), SUM(produced), CASE WHEN MAX(CASE WHEN strftime('%M', record_time) < '30' THEN consumed ELSE 0 END) > MAX(CASE WHEN strftime('%M', record_time) >= '30' THEN consumed ELSE 0 END) THEN MAX(CASE WHEN strftime('%M', record_time) < '30' THEN consumed ELSE 0 END) ELSE MAX(CASE WHEN strftime('%M', record_time) >= '30' THEN consumed ELSE 0 END) END * 2 FROM raw_meter_data GROUP BY strftime('%F %H:00', record_time)`); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to rollup raw meter data %v", err)
		return
	}

	var hourlyCount int64
	var rawCount int64
	if hourlyCount, err = gorm.G[entity.HourlyMeterData](entity.DB()).Where("record_time IS NOT NULL").Count(context.Background(), "record_time"); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to count hourly meter data %v", err)
		return
	}
	if rawCount, err = gorm.G[entity.RawMeterData](entity.DB()).Where("record_time IS NOT NULL").Count(context.Background(), "record_time"); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to count raw meter data %v", err)
		return
	}

	logger.Log.Infof("rolluprawmeterdata: rolled %d records to %d records", rawCount, hourlyCount)
	return nil
}
