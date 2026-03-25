package inventory

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	db, err := sql.Open("mysql", "root:root@tcp(mysql:3306)/orders?parseTime=true")
	if err != nil {
		log.Fatal(err)
	}
	DB = db
}

func ReduceStock(productID string, qty int) bool {
	res, err := DB.Exec("UPDATE inventory SET stock = stock - ? WHERE product_id = ? AND stock >= ?", qty, productID, qty)
	if err != nil {
		log.Println(err)
		return false
	}
	rows, _ := res.RowsAffected()
	return rows > 0
}