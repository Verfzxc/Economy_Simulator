package repository
type Product struct {
ID        string `db:"id"`
Name      string `db:"name"`
BasePrice int    `db:"base_price"`
}
