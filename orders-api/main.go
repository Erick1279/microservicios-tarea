package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	_ "github.com/mattn/go-sqlite3"
)

type Order struct {
	ID     string `json:"id" dynamodbav:"id"`
	Fecha  string `json:"fecha" dynamodbav:"fecha"`
	Estado string `json:"estado" dynamodbav:"estado"`
	Datos  string `json:"datos" dynamodbav:"datos"`
}

func main() {
	dbType := os.Getenv("DB_TYPE")
	if dbType == "" {
		dbType = "sqlite"
	}

	var db *sql.DB
	var ddb *dynamodb.Client

	if dbType == "dynamodb" {
		region := os.Getenv("AWS_REGION")
		if region == "" {
			region = "us-east-1"
		}
		cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
		if err != nil {
			panic(err)
		}
		ddb = dynamodb.NewFromConfig(cfg)
	} else {
		os.MkdirAll("/data", 0755)
		var err error
		db, err = sql.Open("sqlite3", "/data/orders.db")
		if err != nil {
			panic(err)
		}
		db.Exec("CREATE TABLE IF NOT EXISTS orders (id INTEGER PRIMARY KEY AUTOINCREMENT, fecha TEXT, estado TEXT, datos TEXT)")
	}

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			var o Order
			json.NewDecoder(r.Body).Decode(&o)
			if dbType == "dynamodb" {
				o.ID = fmt.Sprintf("%d", time.Now().UnixMilli())
				av, _ := attributevalue.MarshalMap(o)
				ddb.PutItem(context.TODO(), &dynamodb.PutItemInput{
					TableName: aws.String("orders_table"),
					Item:      av,
				})
				w.WriteHeader(201)
				json.NewEncoder(w).Encode(map[string]string{"id": o.ID, "status": "created"})
			} else {
				res, _ := db.Exec("INSERT INTO orders (fecha, estado, datos) VALUES (?, ?, ?)", o.Fecha, o.Estado, o.Datos)
				id, _ := res.LastInsertId()
				w.WriteHeader(201)
				json.NewEncoder(w).Encode(map[string]int64{"id": id})
			}
		} else if r.Method == "GET" {
			if dbType == "dynamodb" {
				out, _ := ddb.Scan(context.TODO(), &dynamodb.ScanInput{
					TableName: aws.String("orders_table"),
				})
				var orders []Order
				attributevalue.UnmarshalListOfMaps(out.Items, &orders)
				if orders == nil {
					orders = []Order{}
				}
				json.NewEncoder(w).Encode(orders)
			} else {
				rows, _ := db.Query("SELECT id, fecha, estado, datos FROM orders")
				defer rows.Close()
				var orders []Order
				for rows.Next() {
					var o Order
					rows.Scan(&o.ID, &o.Fecha, &o.Estado, &o.Datos)
					orders = append(orders, o)
				}
				if orders == nil {
					orders = []Order{}
				}
				json.NewEncoder(w).Encode(orders)
			}
		}
	})

	http.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := strings.TrimPrefix(r.URL.Path, "/orders/")
		if r.Method == "GET" {
			if dbType == "dynamodb" {
				out, err := ddb.GetItem(context.TODO(), &dynamodb.GetItemInput{
					TableName: aws.String("orders_table"),
					Key:       map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: id}},
				})
				if err != nil || out.Item == nil {
					w.WriteHeader(404)
					return
				}
				var o Order
				attributevalue.UnmarshalMap(out.Item, &o)
				json.NewEncoder(w).Encode(o)
			} else {
				var o Order
				err := db.QueryRow("SELECT id, fecha, estado, datos FROM orders WHERE id=?", id).Scan(&o.ID, &o.Fecha, &o.Estado, &o.Datos)
				if err != nil {
					w.WriteHeader(404)
					return
				}
				json.NewEncoder(w).Encode(o)
			}
		} else if r.Method == "PUT" {
			var o Order
			json.NewDecoder(r.Body).Decode(&o)
			if dbType == "dynamodb" {
				o.ID = id
				av, _ := attributevalue.MarshalMap(o)
				ddb.PutItem(context.TODO(), &dynamodb.PutItemInput{
					TableName: aws.String("orders_table"),
					Item:      av,
				})
			} else {
				db.Exec("UPDATE orders SET fecha=?, estado=?, datos=? WHERE id=?", o.Fecha, o.Estado, o.Datos, id)
			}
			json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
		} else if r.Method == "DELETE" {
			if dbType == "dynamodb" {
				ddb.DeleteItem(context.TODO(), &dynamodb.DeleteItemInput{
					TableName: aws.String("orders_table"),
					Key:       map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: id}},
				})
			} else {
				db.Exec("DELETE FROM orders WHERE id=?", id)
			}
			json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
		}
	})

	http.ListenAndServe(":8002", nil)
}