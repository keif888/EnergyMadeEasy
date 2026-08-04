package commands

import (
	"context"
	"strings"
	"time"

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
	if err = entity.Init(cmd.String("database")); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: database init failed with %v", err)
		return
	}

	if strings.ToLower(cmd.String("loglevel")) == "debug" {
		entity.SetDebug()
	}

	if err = entity.MigrateDatabase(); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: database table migration failed with %v", err)
		return
	}

	rows := 0
	if rows, err = gorm.G[entity.HourlyMeterData](entity.DB()).Where("record_date IS NOT NULL").Delete(ctx); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to delete hourly meter data %v", err)
		return
	}
	logger.Log.Infof("rolluprawmeterdata: removed %d records prior to rollup", rows)

	if rows, err = gorm.G[entity.WeekdayMeterData](entity.DB()).Where("day IS NOT NULL").Delete(ctx); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to delete weekday meter data %v", err)
		return
	}
	logger.Log.Infof("rolluprawmeterdata: removed %d records prior to rollup", rows)

	var newestDate time.Time
	newestDateStr := ""

	if err = gorm.G[entity.RawMeterData](entity.DB()).Select("MAX(record_time)").Row(ctx).Scan(&newestDateStr); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: get max record time failed with %v", err)
		return
	}

	if newestDate, err = time.Parse("2006-01-02T15:04:05Z", newestDateStr); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: unable to parse date %s with %v", newestDateStr, err)
		return
	}

	startDate := newestDate.AddDate(0, 0, cmd.Int("days")*-1).Add(time.Second * 10)

	if err = gorm.G[any](entity.DB()).
		Exec(ctx, `INSERT INTO hourly_meter_data (record_date, hour, day, consumed, produced, exported, imported, controlled_load, demand) 
				SELECT strftime('%F', record_time)
				, strftime('%H', record_time)
				, CAST(strftime('%w', record_time) AS INT)
				, SUM(consumed/multiplier)
				, SUM(produced/multiplier)
				, SUM(exported/multiplier)
				, SUM(imported/multiplier)
				, SUM(controlled_load/multiplier)
				, CASE 
					WHEN MAX(CASE WHEN strftime('%M', record_time) < '30' THEN consumed ELSE 0 END) > MAX(CASE WHEN strftime('%M', record_time) >= '30' THEN consumed ELSE 0 END) 
					THEN MAX(CASE WHEN strftime('%M', record_time) < '30' THEN consumed ELSE 0 END) 
					ELSE MAX(CASE WHEN strftime('%M', record_time) >= '30' THEN consumed ELSE 0 END) 
					END * 2 
				FROM raw_meter_data 
				WHERE record_time > ? 
				GROUP BY strftime('%F %H:00 %w', record_time)`, startDate); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to rollup raw meter data into hourly meter data %v", err)
		return
	}
	/*
		,CASE strftime('%w', record_time)
			WHEN '0' THEN 'SUN'
			WHEN '1' THEN 'MON'
			WHEN '2' THEN 'TUE'
			WHEN '3' THEN 'WED'
			WHEN '4' THEN 'THU'
			WHEN '5' THEN 'FRI'
			WHEN '6' THEN 'SAT'
			ELSE 'ALL'
			END
	*/

	if err = gorm.G[any](entity.DB()).
		Exec(ctx, `INSERT INTO weekday_meter_data (day, hour, consumed, produced, exported, imported, controlled_load, demand, days) 
SELECT CASE strftime('%w', record_time) 
		WHEN '0' THEN 'SUN'
		WHEN '1' THEN 'MON'
		WHEN '2' THEN 'TUE'
		WHEN '3' THEN 'WED'
		WHEN '4' THEN 'THU'
		WHEN '5' THEN 'FRI'
		WHEN '6' THEN 'SAT'
		ELSE 'ALL'
		END
				, strftime('%H:00', record_time)
				, SUM(consumed/multiplier)
				, SUM(produced/multiplier)
				, SUM(exported/multiplier)
				, SUM(imported/multiplier)
				, SUM(controlled_load/multiplier)
				, CASE 
					WHEN MAX(CASE WHEN strftime('%M', record_time) < '30' THEN consumed ELSE 0 END) > MAX(CASE WHEN strftime('%M', record_time) >= '30' THEN consumed ELSE 0 END) 
					THEN MAX(CASE WHEN strftime('%M', record_time) < '30' THEN consumed ELSE 0 END) 
					ELSE MAX(CASE WHEN strftime('%M', record_time) >= '30' THEN consumed ELSE 0 END) 
					END * 2 
				,  COUNT(DISTINCT strftime('%F', record_time))
				FROM raw_meter_data 
				WHERE record_time > ? 
				GROUP BY strftime('%w %H:00', record_time)`, startDate); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to rollup raw meter data into weekday meter data %v", err)
		return
	}

	var hourlyCount int64
	var weekdayCount int64
	var rawCount int64
	if hourlyCount, err = gorm.G[entity.HourlyMeterData](entity.DB()).Where("record_date IS NOT NULL").Count(ctx, "record_date"); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to count hourly meter data %v", err)
		return
	}
	if weekdayCount, err = gorm.G[entity.WeekdayMeterData](entity.DB()).Where("day IS NOT NULL").Count(ctx, "day"); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to count weekday meter data %v", err)
		return
	}
	if rawCount, err = gorm.G[entity.RawMeterData](entity.DB()).Where("record_time IS NOT NULL").Count(ctx, "record_time"); err != nil {
		logger.Log.Errorf("rolluprawmeterdata: failed to count raw meter data %v", err)
		return
	}

	logger.Log.Infof("rolluprawmeterdata: rolled %d records to %d hourly records and %d weekday records", rawCount, hourlyCount, weekdayCount)
	return nil
}
