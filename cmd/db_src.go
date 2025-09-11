package main

import (
	"true2mssql/domain"

	"github.com/upper/db/v4"
)

// берет из конфига настройки ДБ src
func openDbSrc(app domain.Apper) (src db.Session, err error) {
	dbi := &domain.DbInfo{
		Host:   app.Options().Src.Host,
		User:   app.Options().Src.User,
		Pass:   app.Options().Src.Pass,
		File:   app.Options().Src.File,
		Name:   app.Options().Src.DbName,
		Driver: app.Options().Src.Driver,
		Path:   "",
	}
	src, err = dbi.Connect()
	return src, err
}

// берет из конфига настройки ДБ dst
func openDbDst(app domain.Apper) (dst db.Session, err error) {
	opts := app.Options()
	dbi := &domain.DbInfo{
		Host:   opts.Src.Host,
		User:   opts.Src.User,
		Pass:   opts.Src.Pass,
		File:   opts.Src.File,
		Name:   opts.Src.DbName,
		Driver: opts.Src.Driver,
		Path:   "",
	}
	dst, err = dbi.Connect()
	return dst, err
}
