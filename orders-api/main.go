package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "/data/orders.db")
	if err != nil { panic(err) }
	db.Exec("CREATE TABLE IF NOT EXISTS orders (id INTEGER PRIMARY KEY, fecha TEXT, estado TEXT, datos TEXT)")

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			var o map[string]string
			json.NewDecoder(r.Body).Decode(&o)
			res, _ := db.Exec("INSERT INTO orders (fecha, estado, datos) VALUES (?, ?, ?)", o["fecha"], o["estado"], o["datos"])
			id, _ := res.LastInsertId()
			json.NewEncoder(w).Encode(map[string]int64{"id": id})
		} else if r.Method == "GET" {
			rows, _ := db.Query("SELECT id, fecha, estado, datos FROM orders")
			defer rows.Close()
			var orders []map[string]interface{}
			for rows.Next() {
				var id int; var fecha, estado, datos string
				rows.Scan(&id, &fecha, &estado, &datos)
				orders = append(orders, map[string]interface{}{"id": id, "fecha": fecha, "estado": estado, "datos": datos})
			}
			json.NewEncoder(w).Encode(orders)
		}
	})

	http.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := strings.TrimPrefix(r.URL.Path, "/orders/")
		if r.Method == "GET" {
			var fecha, estado, datos string
			err := db.QueryRow("SELECT fecha, estado, datos FROM orders WHERE id=?", id).Scan(&fecha, &estado, &datos)
			if err != nil { w.WriteHeader(404); return }
			json.NewEncoder(w).Encode(map[string]string{"fecha": fecha, "estado": estado, "datos": datos})
		} else if r.Method == "PUT" {
			var o map[string]string
			json.NewDecoder(r.Body).Decode(&o)
			db.Exec("UPDATE orders SET fecha=?, estado=?, datos=? WHERE id=?", o["fecha"], o["estado"], o["datos"], id)
			json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
		} else if r.Method == "DELETE" {
			db.Exec("DELETE FROM orders WHERE id=?", id)
			json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
		}
	})

	http.ListenAndServe(":8002", nil)
}