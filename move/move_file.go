package move

import (
	"fmt"
	"os"
)

func (m *move) MoveTableFile(table string) (string, error) {
	f, err := os.CreateTemp("", table+"_*")
	if err != nil {
		return "", fmt.Errorf("%w", err)
	}
	defer f.Close()
	fmt.Fprintf(f, "INSERT INTO [order_mark_codes_serial_numbers] ([id_order_mark_codes], [gtin], [serial_number], [code], [block_id], [status]) VALUES\n")
	var record map[string]interface{}
	resSrc := m.Src.Collection(table).Find()
	defer resSrc.Close()
	// resDst := dst.Collection(table)
	countInsert := int64(0)
	value := ""
	for resSrc.Next(&record) {
		if value != "" {
			fmt.Fprintf(f, "%s,\n", value)
		}
		value = fmt.Sprintf("(%d, '%s', '%s', '%s', '%s', '%s')", record["id_order_mark_codes"], record["gtin"], record["serial_number"], record["code"], record["block_id"], record["status"])
		countInsert++
		if countInsert > 990 {
			break
		}
	}
	fmt.Fprintf(f, "%s;\n", value)
	return f.Name(), nil
}

func (m *move) ExecFile(file string) (err error) {
	sqlString, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("Error reading file: %w", err)
	}
	_, err = m.Dst.SQL().Exec(string(sqlString))
	return err
}
