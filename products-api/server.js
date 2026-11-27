const express = require('express');
const sqlite3 = require('sqlite3');
const app = express();

app.use(express.json());
const db = new sqlite3.Database('/data/products.db');

db.run("CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY AUTOINCREMENT, nombre TEXT, precio REAL, descripcion TEXT, stock INTEGER)");

app.post('/products', (req, res) => {
    const { nombre, precio, descripcion, stock } = req.body;
    db.run("INSERT INTO products (nombre, precio, descripcion, stock) VALUES (?, ?, ?, ?)", [nombre, precio, descripcion, stock], function(err) {
        res.status(201).json({ id: this.lastID });
    });
});

app.get('/products', (req, res) => {
    db.all("SELECT * FROM products", [], (err, rows) => res.json(rows || []));
});

app.get('/products/:id', (req, res) => {
    db.get("SELECT * FROM products WHERE id = ?", [req.params.id], (err, row) => row ? res.json(row) : res.status(404).json({}));
});

app.put('/products/:id', (req, res) => {
    const { nombre, precio, descripcion, stock } = req.body;
    db.run("UPDATE products SET nombre=?, precio=?, descripcion=?, stock=? WHERE id=?", [nombre, precio, descripcion, stock, req.params.id], () => res.json({ status: "updated" }));
});

app.delete('/products/:id', (req, res) => {
    db.run("DELETE FROM products WHERE id=?", [req.params.id], () => res.json({ status: "deleted" }));
});

app.listen(8003, '0.0.0.0', () => console.log('Products API on 8003'));