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
func openDbDst(app domain.Apper) (src db.Session, err error) {
	dbi := &domain.DbInfo{
		Host:   app.Options().Dst.Host,
		User:   app.Options().Dst.User,
		Pass:   app.Options().Dst.Pass,
		File:   app.Options().Dst.File,
		Name:   app.Options().Dst.DbName,
		Driver: app.Options().Dst.Driver,
		Path:   "",
	}
	src, err = dbi.Connect()
	return src, err
}
