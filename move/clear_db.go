package move

import (
	_ "embed"
)

//go:embed tech.sql
var clearSql string

func (m *move) Clear() (err error) {
	_, err = m.Dst.SQL().Exec(clearSql)
	return err
}
