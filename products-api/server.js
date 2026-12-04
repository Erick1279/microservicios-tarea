const express = require('express');
const fs = require('fs');
const sqlite3 = require('sqlite3');
const { DynamoDBClient } = require('@aws-sdk/client-dynamodb');
const { DynamoDBDocumentClient, PutCommand, ScanCommand, GetCommand, DeleteCommand } = require('@aws-sdk/lib-dynamodb');

const app = express();
app.use(express.json());

const DB_TYPE = process.env.DB_TYPE || 'sqlite';
let db;
let ddb;

if (DB_TYPE === 'dynamodb') {
    const client = new DynamoDBClient({ region: process.env.AWS_REGION || 'us-east-1' });
    ddb = DynamoDBDocumentClient.from(client);
} else {
    fs.mkdirSync('/data', { recursive: true });
    db = new sqlite3.Database('/data/products.db');
    db.run("CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY AUTOINCREMENT, nombre TEXT, precio REAL, descripcion TEXT, stock INTEGER)");
}

app.post('/products', async (req, res) => {
    const { nombre, precio, descripcion, stock } = req.body;
    if (DB_TYPE === 'dynamodb') {
        const id = String(Date.now());
        await ddb.send(new PutCommand({
            TableName: 'products_table',
            Item: { id, nombre, precio, descripcion, stock }
        }));
        return res.status(201).json({ id, status: 'created' });
    }
    db.run("INSERT INTO products (nombre, precio, descripcion, stock) VALUES (?, ?, ?, ?)", [nombre, precio, descripcion, stock], function(err) {
        res.status(201).json({ id: this.lastID });
    });
});

app.get('/products', async (req, res) => {
    if (DB_TYPE === 'dynamodb') {
        const data = await ddb.send(new ScanCommand({ TableName: 'products_table' }));
        return res.json(data.Items || []);
    }
    db.all("SELECT * FROM products", [], (err, rows) => res.json(rows || []));
});

app.get('/products/:id', async (req, res) => {
    if (DB_TYPE === 'dynamodb') {
        const data = await ddb.send(new GetCommand({ TableName: 'products_table', Key: { id: req.params.id } }));
        return data.Item ? res.json(data.Item) : res.status(404).json({});
    }
    db.get("SELECT * FROM products WHERE id = ?", [req.params.id], (err, row) => row ? res.json(row) : res.status(404).json({}));
});

app.put('/products/:id', async (req, res) => {
    const { nombre, precio, descripcion, stock } = req.body;
    if (DB_TYPE === 'dynamodb') {
        await ddb.send(new PutCommand({
            TableName: 'products_table',
            Item: { id: req.params.id, nombre, precio, descripcion, stock }
        }));
        return res.json({ status: 'updated' });
    }
    db.run("UPDATE products SET nombre=?, precio=?, descripcion=?, stock=? WHERE id=?", [nombre, precio, descripcion, stock, req.params.id], () => res.json({ status: "updated" }));
});

app.delete('/products/:id', async (req, res) => {
    if (DB_TYPE === 'dynamodb') {
        await ddb.send(new DeleteCommand({ TableName: 'products_table', Key: { id: req.params.id } }));
        return res.json({ status: 'deleted' });
    }
    db.run("DELETE FROM products WHERE id=?", [req.params.id], () => res.json({ status: "deleted" }));
});

app.listen(8003, '0.0.0.0', () => console.log('Products API on 8003'));