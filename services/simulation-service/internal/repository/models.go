package repository
import "time"
type Tick struct {
ID         string    `db:"id"`
TickNumber int       `db:"tick_number"`
CreatedAt  time.Time `db:"created_at"`
}
