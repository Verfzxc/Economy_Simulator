package repository
import "time"
type Deal struct {
ID          string    `db:"id"`
BuyOrderID  string    `db:"buy_order_id"`
SellOrderID string    `db:"sell_order_id"`
Price       int       `db:"price"`
Quantity    int       `db:"quantity"`
CreatedAt   time.Time `db:"created_at"`
}
