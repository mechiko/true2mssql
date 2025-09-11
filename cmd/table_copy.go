package main

var tablesMove = []string{
	"product_guides",
	"order_mark_codes",
	"order_mark_utilisation",
	"order_mark_commissioning",
	"order_mark_commissioning_aggregations",
	"order_mark_commissioning_atk",
	"order_mark_aggregation",
	"order_mark_atk",
	"order_mark_connecting_tap",
	"order_mark_service_providers",
}

var tablesMoveBatch = []string{
	"order_mark_codes_serial_numbers",
	"order_mark_utilisation_codes",
	"order_mark_commissioning_codes",
	"order_mark_aggregation_codes",
	"order_mark_atk_codes",
	"order_mark_connecting_tap_codes",
}

var tableFields = map[string][]string{
	"order_mark_codes_serial_numbers": {"id_order_mark_codes", "gtin", "serial_number", "code", "block_id", "status"},
	"order_mark_utilisation_codes":    {"id_order_mark_utilisation", "serial_number", "code", "status"},
	"order_mark_commissioning_codes":  {"id_order_mark_commissioning", "id_order_mark_utilisation", "id_order_mark_codes", "serial_number", "code", "tnved", "price", "nds", "excise", "status", "product_name", "product_gtin", "product_declaration_number", "product_declaration_date", "report_date", "report_id", "product_certificate_number", "product_certificate_date", "product_state_number", "product_state_date", "water_license_number", "water_license_date", "water_well_number"},
	"order_mark_aggregation_codes":    {"id_order_mark_aggregation", "serial_number", "code", "status"},
	"order_mark_atk_codes":            {"id_order_mark_atk", "id_order_mark_utilisation", "id_order_mark_codes", "serial_number", "code", "status", "gtin", "report_date", "report_id"},
	"order_mark_connecting_tap_codes": {"id_order_mark_connecting_tap", "serial_number", "code", "connect_date", "expiration_date", "status"},
}
