package repository
type Bot struct {
ID        string `db:"id"`
CompanyID string `db:"company_id"`
Strategy  string `db:"strategy"`
}
