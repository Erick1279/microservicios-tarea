from flask import Flask, request, jsonify
import sqlite3
import os

app = Flask(__name__)
DB_PATH = '/data/users.db'

def init_db():
    with sqlite3.connect(DB_PATH) as conn:
        conn.execute('CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, nombre TEXT, correo TEXT, password TEXT)')

@app.route('/users', methods=['POST'])
def create_user():
    data = request.json
    with sqlite3.connect(DB_PATH) as conn:
        conn.execute("INSERT INTO users (nombre, correo, password) VALUES (?, ?, ?)", (data['nombre'], data['correo'], data['password']))
    return jsonify({"status": "created"}), 201

@app.route('/users', methods=['GET'])
def get_users():
    with sqlite3.connect(DB_PATH) as conn:
        users = conn.execute("SELECT * FROM users").fetchall()
    return jsonify([{"id": u[0], "nombre": u[1], "correo": u[2]} for u in users])

@app.route('/users/<int:id>', methods=['GET', 'PUT', 'DELETE'])
def manage_user(id):
    with sqlite3.connect(DB_PATH) as conn:
        if request.method == 'GET':
            u = conn.execute("SELECT * FROM users WHERE id=?", (id,)).fetchone()
            return jsonify({"id": u[0], "nombre": u[1], "correo": u[2]}) if u else ({"error": "Not found"}, 404)
        elif request.method == 'PUT':
            data = request.json
            conn.execute("UPDATE users SET nombre=?, correo=?, password=? WHERE id=?", (data['nombre'], data['correo'], data['password'], id))
            return jsonify({"status": "updated"})
        elif request.method == 'DELETE':
            conn.execute("DELETE FROM users WHERE id=?", (id,))
            return jsonify({"status": "deleted"})

if __name__ == '__main__':
    init_db()
    app.run(host='0.0.0.0', port=8000)