package order

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"time"
)

var DB *sql.DB

func ConnectDB() {
	dsn := "root:root@tcp(mysql:3306)/orders?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	DB = db
}

func CreateOrder(userID, productID string, qty int) string {
	orderID := fmt.Sprintf("order-%d", time.Now().UnixNano())
	DB.Exec("INSERT INTO orders(order_id,user_id,product_id,quantity,status) VALUES(?,?,?,?,?)",
		orderID, userID, productID, qty, "pending")
	return orderID
}

func MarkOrderCompleted(orderID string) {
	DB.Exec("UPDATE orders SET status=? WHERE order_id=?", "completed", orderID)
}

func CheckInventory(productID string, qty int) bool {
	var stock int
	DB.QueryRow("SELECT stock FROM inventory WHERE product_id=?", productID).Scan(&stock)
	return stock >= qty
}