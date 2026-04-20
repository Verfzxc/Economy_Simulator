package repository
type Factory struct {
ID             string `db:"id"`
CompanyID      string `db:"company_id"`
ResourceID     string `db:"resource_id"`
ProductionRate int    `db:"production_rate"`
CostPerTick    int    `db:"cost_per_tick"`
}
