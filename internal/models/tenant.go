package models

type Tenant struct {
	ID     int    `db:"id" json:"id"`
	Name   string `db:"name" json:"name"`
	DBName string `db:"db_name" json:"db_name"`
	Active bool   `db:"active" json:"active"`
}

type TenantSettings struct {
	TenantID int `db:"tenant_id" json:"tenant_id"`
}
