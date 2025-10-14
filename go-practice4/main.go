package main

import (
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"github.com/jmoiron/sqlx"
)

type User struct {
	ID      int     `db:"id"`
	Name    string  `db:"name"`
	Email   string  `db:"email"`
	Balance float64 `db:"balance"`
}

func connectDB() (*sqlx.DB, error) {
	dsn := "host=localhost port=5430 user=user password=password dbname=mydatabase sslmode=disable"
	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func InsertUser(db *sqlx.DB, user User) error {
	query := `INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`
	_, err := db.NamedExec(query, user)
	return err
}

func GetAllUsers(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT * FROM users ORDER BY id")
	return users, err
}

func GetUserByID(db *sqlx.DB, id int) (User, error) {
	var user User
	err := db.Get(&user, "SELECT * FROM users WHERE id = $1", id)
	return user, err
}

func TransferBalance(db *sqlx.DB, fromID int, toID int, amount float64) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}

	var sender User
	if err := tx.Get(&sender, "SELECT * FROM users WHERE id=$1", fromID); err != nil {
		tx.Rollback()
		return fmt.Errorf("sender not found")
	}

	if sender.Balance < amount {
		tx.Rollback()
		return fmt.Errorf("insufficient funds")
	}

	var receiver User
	if err := tx.Get(&receiver, "SELECT * FROM users WHERE id=$1", toID); err != nil {
		tx.Rollback()
		return fmt.Errorf("receiver not found")
	}

	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id = $2", amount, fromID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id = $2", amount, toID)
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatalf("Error connecting to DB: %v", err)
	}
	defer db.Close()

	fmt.Println("✅ Connected to database")

	err = InsertUser(db, User{Name: "Alice", Email: "alice@example.com", Balance: 200})
	if err != nil {
		log.Println("Insert Alice:", err)
	}
	err = InsertUser(db, User{Name: "Bob", Email: "bob@example.com", Balance: 100})
	if err != nil {
		log.Println("Insert Bob:", err)
	}

	users, _ := GetAllUsers(db)
	fmt.Println("📋 Before transfer:")
	for _, u := range users {
		fmt.Printf("%d | %s | %.2f\n", u.ID, u.Name, u.Balance)
	}

	fmt.Println("\n💸 Transferring 50.00 from Alice to Bob...")
	err = TransferBalance(db, 1, 2, 50.00)
	if err != nil {
		log.Println("Transfer failed:", err)
	} else {
		fmt.Println("✅ Transfer completed successfully!")
	}

	users, _ = GetAllUsers(db)
	fmt.Println("\n📋 After transfer:")
	for _, u := range users {
		fmt.Printf("%d | %s | %.2f\n", u.ID, u.Name, u.Balance)
	}
}
