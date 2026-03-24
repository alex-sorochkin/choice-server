package model

// Comment представляет пользовательский комментарий к продукту.
type Comment struct {
	ID        int64  `db:"id"`
	UserID    int32  `db:"user_id"`
	ProductID int64  `db:"product_id"`
	Comment   string `db:"comment"`
}
