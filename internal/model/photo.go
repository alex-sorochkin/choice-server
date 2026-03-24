package model

// Photo представляет фотографию продукта, хранимую в базе данных.
type Photo struct {
	ID        int64  `db:"id"`
	ProductID int32  `db:"product_id"`
	UserID    int32  `db:"user_id"`
	FileName  string `db:"file_name"`
	FileData  []byte `db:"file_data"`
	IsMain    bool   `db:"is_main"`
}
