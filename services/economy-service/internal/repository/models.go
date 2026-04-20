package repository
import "time"
type ResourcePrice struct {
ResourceID string    `db:"resource_id"`
Price      int       `db:"price"`
UpdatedAt  time.Time `db:"updated_at"`
}
