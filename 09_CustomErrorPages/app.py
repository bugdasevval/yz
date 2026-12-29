from flask import Flask, render_template, request
from flask_mysqldb import MySQL  
from werkzeug.security import generate_password_hash, check_password_hash
import yaml 
import os


app = Flask(__name__) 


db = yaml.load(open('db.yaml'), Loader=yaml.FullLoader)  
app.config['MYSQL_HOST'] = db['mysql_host']  
app.config['MYSQL_USER'] = db['mysql_user']  
app.config['MYSQL_PASSWORD'] = db['mysql_password']  
app.config['MYSQL_DB'] = db['mysql_db']  
app.config['MYSQL_CURSORCLASS'] = 'DictCursor' 
mysql = MySQL(app) 


@app.route('/', methods=['GET', 'POST'])  
def index():  
    if request.method == 'POST':  
        name = request.form['name']  
        age = request.form['age']  
        password = generate_password_hash(request.form['password'])
        cur = mysql.connection.cursor()  
        cur.execute("INSERT INTO employee(name, age, password) VALUES(%s, %s, %s)", (name, age, password))  
        mysql.connection.commit()  
        cur.close()  
    return render_template('index.html')
 
@app.route('/employees', methods=['GET', 'POST'])  
def employees():  
    cur = mysql.connection.cursor()  
    resultValue = cur.execute("SELECT * FROM employee")  
    if resultValue > 0:  
        employeeDetails = cur.fetchall()  
        return render_template('employees.html', employeeDetails=employeeDetails)  
    else:  
        return "No Employees Found"  
    
if __name__ == '__main__':
    app.run()

    
        

