package repository
import "time"
type Transaction struct {
ID        string    `db:"id"`
CompanyID string    `db:"company_id"`
Type      string    `db:"type"`
EntityID  string    `db:"entity_id"`
Amount    int       `db:"amount"`
CreatedAt time.Time `db:"created_at"`
}
