package main

import (
	"fmt"
	"path/filepath"
	"time"
	"true2mssql/app"
	"true2mssql/config"
	"true2mssql/move"
	"true2mssql/zaplog"

	"github.com/mechiko/utility"
	"github.com/upper/db/v4"
)

func main() {
	cfg, err := config.New("", *home)
	if err != nil {
		errMessageExit(nil, "ошибка конфигурации", err)
	}

	var logsOutConfig = map[string][]string{
		"logger": {"stdout", filepath.Join(cfg.LogPath(), config.Name)},
	}
	zl, err := zaplog.New(logsOutConfig, config.Mode == "development")
	if err != nil {
		errMessageExit(nil, "ошибка создания логера", err)
	}

	lg, err := zl.GetLogger("logger")
	if err != nil {
		errMessageExit(nil, "ошибка получения логера", err)
	}
	loger := lg.Sugar()
	loger.Debug("zaplog started")
	loger.Infof("mode = %s", config.Mode)
	if cfg.Warning() != "" {
		loger.Infof("pkg:config warning %s", cfg.Warning())
	}

	errProcessExit := func(title string, err error) {
		errMessageExit(loger, title, err)
	}
	// создаем приложение с опциями из конфига и логером основным
	app := app.New(cfg, loger, dir)
	app.SetDbSelfPath(cfg.ConfigPath())
	// бд основные находятся в текущем каталоге если не переопределено в настройках
	app.SetDefaultDbPath("")
	// убираем log upper slow query
	db.LC().SetLevel(db.LogLevelError)
	src, err := openDbSrc(app)
	if err != nil {
		errProcessExit("ошибка открытия БД источник", err)
	}
	defer src.Close()
	dst, err := openDbDst(app)
	if err != nil {
		errProcessExit("ошибка открытия БД назначения", err)
	}
	defer dst.Close()
	loger.Info("начинаем очистку БД со сбросом автоинкремента")
	mv := move.New(app, src, dst)
	err = mv.Clear()
	if err != nil {
		utility.MessageBox("Предупреждение", err.Error())
	}

	loger.Info("очистка завершена успешно")
	start := time.Now()
	for _, table := range tablesMove {
		loger.Infof("копируем таблицу %s", table)
		start := time.Now()
		count, err := mv.MoveTableTx(table)
		if err != nil {
			errProcessExit("ошибка открытия БД источник", err)
		}
		loger.Infof("таблица %s скопировано %d записей за %s", table, count, time.Since(start))
	}
	for _, table := range tablesMoveBatch {
		loger.Infof("копируем batch таблицу %s", table)
		start := time.Now()
		fields, exist := tableFields[table]
		if !exist {
			errProcessExit("ошибка выполнения", fmt.Errorf("по таблице %s нет полей", table))
		}
		count, err := mv.MoveBatchTx(table, fields)
		if err != nil {
			errProcessExit("ошибка выполнения MoveBatchTx", err)
		}
		loger.Infof("таблица %s скопировано %d записей за %s", table, count, time.Since(start))
	}
	loger.Infof("общее время копирования %s", time.Since(start))
	// завершаем все логи
	zl.Shutdown()
}
