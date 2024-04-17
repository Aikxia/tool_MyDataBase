from flask import Flask, request,jsonify
import sqlite3
import os
from flask_cors import CORS
import json
from collections import defaultdict
from typing import List, Any
from datetime import datetime, timedelta

import sqlite3
import mysql.connector


app = Flask(__name__)
dbDir = os.path.join(os.path.dirname(__file__), 'english.db')
CORS(app)



 # 创建数组
days_to_add = [1, 2, 3, 5, 8, 13, 21]

# 获取今日要记忆的单词数据,通过表格table_todaysWords显示
@app.route('/query/todayswords', methods=['GET'])
def todayswords():
    today = datetime.today()
    year = today.year
    month = today.month
    day = today.day
    date_str = f"{year}-{month:02d}-{day:02d}" #sqlite在比较大于小于日期字符串时，默认用的格式就是这个，不然那查不出来

    results=Excute('SELECT * FROM review_schedule WHERE day21 >= %s',(date_str,))

    linkDaysArr=[]
      # 定义结构体

    allDays=[]
    for r in results:
        if r.get("day1")==date_str or r.get("day2")==date_str or r.get("day3")==date_str\
        or r.get("day5")==date_str or r.get("day8")==date_str or r.get("day13")==date_str\
        or r.get("day21")==date_str:
            dateStr=r.get("link_date")
            linkDaysArr.append(dateStr)
            results=Excute('SELECT * FROM stardict WHERE first_meeting_date = %s',(dateStr,))
            oneDay = {
                "dateStr": dateStr,
                "count": len(results),
                "Arr": results
            }
            allDays.append(oneDay)
    
    # results=query('SELECT * FROM stardict WHERE first_meeting_date IN ({})'.format(','.join('%s' for _ in range(len((linkDaysArr))))),linkDaysArr)





    # 将字典列表转换成JSON格式并返回ensure_ascii=False参数确保非ASCII字符（如中文或其他Unicode字符）不会被转义，而是直接以UTF-8编码输出
    # return_data = json.dumps(results, ensure_ascii=False)
    return jsonify(allDays)

#返回树形图数据结构
def GetTreeData(results:list, key:str,value:str="") -> list:
    # 初始化一个空字典，键是字符串，值是字符串数组
    sense_group_map = {}
    # 遍历结果列表
    for item in results:
        # 获取 "sense_group" 字段的值作为键
        sense_group_key = item[key]

        if value!="":
            # 获取 "sense_group_1" 字段的值，这里我们假设它是一个字符串
            sense_group_value = item[value]

            if sense_group_value!="" and sense_group_value!=None:
                # 如果 "sense_group_1" 字段已经是字符串数组，直接使用
                # 如果不是，将其转换为一个字符串数组
                if isinstance(sense_group_value, list):
                    sense_group_value = sense_group_value
                else:
                    sense_group_value = [sense_group_value]

                # 添加到映射字典中，如果键已存在，则扩展数组，否则创建新键
                if sense_group_key in sense_group_map:
                    sense_group_map[sense_group_key].extend(sense_group_value)
                else:
                    sense_group_map[sense_group_key] = sense_group_value
        else:
            if item[key]!=None and item[key]!='':
                sense_group_map[sense_group_key] = ""

    # 去除映射字典中每个数组的重复元素
    for key in sense_group_map:
        sense_group_map[key] = list(set(sense_group_map[key]))

    # 用于构建最终 JSON 格式数据的结构
    data_structure = []

    # 遍历映射并构建嵌套的数组结构
    for key, values in sense_group_map.items():
        # 对于每个顶级键，创建一个字典并添加到 data_structure 列表中
        current_level = {
            'label': key,
            'children': []
        }
        # 遍历当前键的值
        for value in values:
            # 对于每个值，创建一个子字典并添加到 current_level 的 'children' 列表中
            child_level = {
                'label': value,
                'children': []
            }
            # 如果子项还有更深层次的子项，继续添加
            # 这里假设每个子项的子项也是字符串数组
            # if isinstance(value, list):
            #     for sub_value in value:
            #         child_level['children'].append({
            #             'label': sub_value,
            #             'children': []  # 根据实际情况，这里可能是其他结构
            #         })
            # 将子字典添加到 current_level 的 'children' 列表中
            current_level['children'].append(child_level)
        # 将当前层级的结构添加到最终的数据结构中
        data_structure.append(current_level)
    return data_structure

def Excute(queryStr, args=()) -> list: #*args会导致 cursor.execute(queryStr,args)出错，一直认为只传了一个参数
    #  # 连接到SQLite数据库
    # conn = mysql.connector.connect(dbDir)#连不上是因为用了相对路径
    # cursor = conn.cursor()
    # 连接到 SQLite 数据库
    conn = mysql.connector.connect(
        host='localhost',
        user='root',
        password='123456',
        database='sqlite3')
    # 执行数据库查询操作
    cursor = conn.cursor()
    if len(args) == 0:
        cursor.execute(queryStr)
    else:
        cursor.execute(queryStr, args)
    
    data = cursor.fetchall()
    cursor.close()
    conn.commit()

    results = []
    if len(data)!=0:
        # 获取字段名
        fields = [description[0] for description in cursor.description]
        # 将查询结果转换成包含字段名的字典列表
        for row in data:
            row_dict = dict(zip(fields, row))
            results.append(row_dict)
    return results

# 获取意群中的所有一级二级目录,通过树形图tree_1to2显示
@app.route('/query/tree_1to2', methods=['GET'])
def tree_1to2():
    # results=query('SELECT * FROM stardict WHERE "sense_group" IS not NULL',None) #会报错TypeError: object of type 'NoneType' has no len()
    results=Excute('SELECT * FROM stardict WHERE sense_group IS not NULL')
    data_structure=GetTreeData(results,'sense_group','sense_group_1')
    return jsonify(data_structure)

# 获取意群中的所有三级及其以上目录,通过树形图tree_3toN显示
@app.route('/query/tree_3toN', methods=['POST'])
def tree_3toN():
    # 获取 POST 请求的 JSON 数据
    data = request.get_json()
    # 从 JSON 数据中获取 'label' 字段的值
    label = data.get('label')
    results=Excute('SELECT * FROM stardict WHERE sense_group_1 = %s', (label,))
    data_structure=GetTreeData(results,'sense_group_2')
    return jsonify(data_structure)

# 获取3级意群的信息
@app.route('/query/sense_group_2', methods=['POST'])
def senseGroup_2():
    data = request.get_json()
    label = data.get('label')
    results=Excute('SELECT * FROM stardict WHERE sense_group_2 = %s', (label,))
    return jsonify(results)

#插入从今天起的记忆曲线日历
@app.route('/insert/gen_days_to_schedule', methods=['GET'])
def gen_days_to_schedule():
    today = datetime.today()
    year = today.year
    month = today.month
    day = today.day
    date_str = f"{year}-{month:02d}-{day:02d}"

    # 计算新日期并存入数据库
    allDays=[8]
    allDays[0]=date_str
    for days in days_to_add:
        days-=1
        new_date = today + timedelta(days=days)
        new_date_str = f"{new_date.year}-{new_date.month:02d}-{new_date.day:02d}"
        allDays.append(new_date_str)
    Excute("INSERT INTO review_schedule (link_date, day1,day2,day3,day5,day8,day13,day21) VALUES (%s,%s, %s, %s, %s, %s, %s, %s)", allDays)

    return jsonify("")

if __name__ == '__main__': #放到所有@app.route函数之前会导致请求过不来=404
    app.run(host='localhost',port=8081)