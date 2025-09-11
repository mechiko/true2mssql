package move

import (
	"time"

	"github.com/upper/db/v4"
)

func (m *move) MoveTableTx(table string) (count int64, err error) {
	count = 0
	err = m.Dst.Tx(func(tx db.Session) (err error) {
		count, err = m.MoveTable(tx, table)
		return err
	})
	return count, err
}

func (m *move) MoveTable(dst db.Session, table string) (int64, error) {
	start := time.Now()
	// var record domain.Order
	var record map[string]interface{}
	resSrc := m.Src.Collection(table).Find()
	defer resSrc.Close()
	resDst := dst.Collection(table)
	countInsert := int64(0)
	for resSrc.Next(&record) {
		// orderIdSrc := order["id"].(int64)
		// delete(order, "id")
		// order["id"] = 0
		// delete(order, "id")
		err := resDst.InsertReturning(&record)
		if err != nil {
			m.Logger().Errorf("insert order to mssql error %s", err.Error())
		}
		// orderIdDst := order["id"].(int64)
		// m.OrderMarkCodes[orderIdSrc] = orderIdDst
		countInsert++
	}
	m.Logger().Infof("в %s вставлено %d за %s", table, countInsert, time.Since(start))
	return int64(countInsert), nil
}
