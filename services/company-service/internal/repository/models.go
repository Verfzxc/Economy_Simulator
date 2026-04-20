package repository
import "time"
type Company struct {
ID        string    `db:"id"`
OwnerID   string    `db:"owner_id"`
Name      string    `db:"name"`
Balance   int64     `db:"balance"`
Rating    int       `db:"rating"`
CreatedAt time.Time `db:"created_at"`
}
