package repository
type Inventory struct {
ID         string `db:"id"`
CompanyID  string `db:"company_id"`
ResourceID string `db:"resource_id"`
Quantity   int    `db:"quantity"`
}
