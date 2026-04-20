package repository
import "time"
type Order struct {
ID         string    `db:"id"`
CompanyID  string    `db:"company_id"`
ResourceID string    `db:"resource_id"`
OrderType  bool      `db:"order_type"`
Quantity   int       `db:"quantity"`
Price      int       `db:"price"`
CreatedAt  time.Time `db:"created_at"`
}
