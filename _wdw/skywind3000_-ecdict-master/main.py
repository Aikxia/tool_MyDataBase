from flask import Flask, jsonify
import sqlite3
import os
from flask_cors import CORS
import json

app = Flask(__name__)
dbDir = os.path.join(os.path.dirname(__file__), 'english.db')
CORS(app)


@app.route('/api/data', methods=['GET'])
def get_data():
    # 连接到SQLite数据库
    conn = sqlite3.connect(dbDir)
    cursor = conn.cursor()
    # 执行数据库查询操作
    cursor.execute('SELECT * FROM stardict LIMIT 5')#连不上是因为用了相对路径
    data = cursor.fetchall()
    
   # 获取字段名
    fields = [description[0] for description in cursor.description]

    # 将查询结果转换成包含字段名的字典列表
    results = []
    for row in data:
        row_dict = dict(zip(fields, row))
        results.append(row_dict)

    # 将字典列表转换成JSON格式并返回ensure_ascii=False参数确保非ASCII字符（如中文或其他Unicode字符）不会被转义，而是直接以UTF-8编码输出
    # return_data = json.dumps(results, ensure_ascii=False)
    return jsonify(results)

if __name__ == '__main__':
    app.run(host='localhost',port=8081)