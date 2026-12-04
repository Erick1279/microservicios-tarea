from flask import Flask, request, jsonify
import sqlite3
import os
import time
import boto3

app = Flask(__name__)
DB_TYPE = os.getenv('DB_TYPE', 'sqlite')
DB_PATH = '/data/users.db'

if DB_TYPE == 'dynamodb':
    dynamodb = boto3.resource('dynamodb', region_name=os.getenv('AWS_REGION', 'us-east-1'))
    table = dynamodb.Table('users_table')

def init_db():
    if DB_TYPE == 'sqlite':
        os.makedirs('/data', exist_ok=True)
        with sqlite3.connect(DB_PATH) as conn:
            conn.execute('CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, nombre TEXT, correo TEXT, password TEXT)')

@app.route('/users', methods=['POST'])
def create_user():
    data = request.json
    if DB_TYPE == 'dynamodb':
        user_id = str(int(time.time() * 1000))
        table.put_item(Item={
            'id': user_id,
            'nombre': data['nombre'],
            'correo': data['correo'],
            'password': data['password']
        })
        return jsonify({"status": "created", "id": user_id}), 201
    with sqlite3.connect(DB_PATH) as conn:
        cur = conn.execute("INSERT INTO users (nombre, correo, password) VALUES (?, ?, ?)", (data['nombre'], data['correo'], data['password']))
        return jsonify({"status": "created", "id": cur.lastrowid}), 201

@app.route('/users', methods=['GET'])
def get_users():
    if DB_TYPE == 'dynamodb':
        items = table.scan().get('Items', [])
        return jsonify([{"id": u['id'], "nombre": u.get('nombre'), "correo": u.get('correo')} for u in items])
    with sqlite3.connect(DB_PATH) as conn:
        users = conn.execute("SELECT id, nombre, correo FROM users").fetchall()
    return jsonify([{"id": u[0], "nombre": u[1], "correo": u[2]} for u in users])

@app.route('/users/<id>', methods=['GET', 'PUT', 'DELETE'])
def manage_user(id):
    if DB_TYPE == 'dynamodb':
        if request.method == 'GET':
            u = table.get_item(Key={'id': str(id)}).get('Item')
            return jsonify({"id": u['id'], "nombre": u.get('nombre'), "correo": u.get('correo')}) if u else (jsonify({"error": "Not found"}), 404)
        elif request.method == 'PUT':
            data = request.json
            table.put_item(Item={'id': str(id), 'nombre': data['nombre'], 'correo': data['correo'], 'password': data['password']})
            return jsonify({"status": "updated"})
        elif request.method == 'DELETE':
            table.delete_item(Key={'id': str(id)})
            return jsonify({"status": "deleted"})
    with sqlite3.connect(DB_PATH) as conn:
        if request.method == 'GET':
            u = conn.execute("SELECT id, nombre, correo FROM users WHERE id=?", (id,)).fetchone()
            return jsonify({"id": u[0], "nombre": u[1], "correo": u[2]}) if u else (jsonify({"error": "Not found"}), 404)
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