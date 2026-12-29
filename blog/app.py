from flask import Flask, render_template, request, flash, session, redirect, url_for
from flask_bootstrap import Bootstrap
from flask_mysqldb import MySQL
from werkzeug.security import generate_password_hash, check_password_hash
from flask_ckeditor import CKEditor
from wtforms import TextAreaField

import yaml
import os

app = Flask(__name__) #Flask uygulamasını oluşturur.
Bootstrap(app)        #Bootstrap'i bu Flask uygulamasına entegre eder.

db = yaml.load(open('db.yaml'))
app.config['MYSQL_HOST'] = db['mysql_host']
app.config['MYSQL_USER'] = db['mysql_user']
app.config['MYSQL_PASSWORD'] = db['mysql_password']
app.config['MYSQL_DB'] = db['mysql_db']
app.config['MYSQL_CURSORCLASS'] = db['DictCursor']
mysql = MySQL(app)

app.config['SECRET_KEY'] = os.urandom(24)

CKEditor(app)

@app.route('/', methods=['GET'])
def index():
    cur = mysql.connection.cursor()
    result = cur.execute("SELECT * FROM blog")
    if result > 0:
        blogs = cur.fetchall()
        cur.close()
        return render_template('index.html', blog=blogs) #Python'daki blogs değişkenini HTML tarafında blog isminde kullanıma aç.
    cur.close()
    return render_template('index.html', blog=None)
    
@app.route('/about/', methods=['GET'])
def about():
    return render_template('about.html')

@app.route('/register/', methods=['GET', 'POST'])
def register():
    if request.method == 'POST':
        userDetails = request.form
        #print (userDetails)
        if userDetails['password'] != userDetails['confirm_password']:
            flash('Passwords do not match!', 'danger')
            return render_template('register.html')
        cur = mysql.connection.cursor()
        cur.execute("INSERT INTO users(firstname, lastname, username, email, password) VALUES(%s, %s, %s, %s, %s)", (userDetails['firstname'], userDetails['lastname'], userDetails['username'], userDetails['email'], generate_password_hash(userDetails['password'])))
        #firstname → veritabanındaki sütunun adı
        #userDetails['firstname'] → formdan gelen gerçek değer
        mysql.connection.commit()
        cur.close()
        flash('You have successfully registered!', 'success')
        return redirect(url_for('/login'))
    return render_template('register.html')

@app.route('/login/', methods=['GET', 'POST'])
def login():
    if request.method == 'POST':
        userForm = request.form
        username = userForm['username']
        cur = mysql.connection.cursor()
        result = cur.execute("SELECT * FROM users WHERE username = %s", [username])
        if result > 0:
            _user = cur.fetchone() #execute() sorguyu çalıştırıyor ve sonucu cursor'ın içinde tutuyor.
                                   #fetchone() ise cursor'ın tuttuğu sorgu sonucundan bir satırı alıp _user değişkenine atıyor.
            if check_password_hash(_user['password'], userForm['password']):
                session['login'] = True #kullanıcı giriş yaptıysa session'da login değişkenini True yap.
                session['firstname'] = _user['firstname']
                session['lastname'] = _user['lastname']
                flash('welcome, ' + session['firstname'] + ' ' + session['lastname'] + ', you have been successfully logged in!', 'success')
            else:
                cur.close()
                flash('user not found!', 'danger')
                return render_template('login.html')
        else:
            cur.close()
            flash('user not found!', 'danger')
            return render_template('login.html')
        cur.close()
        return redirect(url_for('index'))
    
    return render_template('login.html') #get isteğinde doğrudan burası client'e gönderilir.

@app.route('/blogs/<int:id>/', methods=['GET'])
def blogs(id):
    cur = mysql.connection.cursor()
    result = cur.execute("SELECT * FROM blog WHERE blogid = {}".format(id))
    if result > 0:
        blog = cur.fetchone()

        return render_template('blogs.html', blog=blog)
    return "blog not found"

@app.route('/add-blog/', methods=['GET', 'POST'])
def add_blog(id):
    if request.method == 'POST':
        blogPost = request.form
        title = blogPost['title']
        body = blogPost['body']
        author = session['firstname'] + ' ' + session['lastname']
        cur = mysql.connection.cursor()
        cur.execute("INSERT INTO blog(title, body, author) VALUES(%s, %s, %s)", (title, body, author))
        mysql.connection.commit()
        cur.close()
        flash('Blog post has been successfully added!', 'success')
        return redirect('/')
        return render_template('add-blog.html')

@app.route('/my-blogs/', methods=['GET', 'POST'])
def my_blogs():
        author = session['firstname'] + ' ' + session['lastname']
        cur = mysql.connection.cursor()
        result = cur.execute("SELECT * FROM blog WHERE author = %s", [author])        
        if result > 0:
            blogs = cur.fetchall()            
            return render_template('my-blogs.html', blogs=blogs)
        else:
            return render_template('my-blogs.html', blogs=None)
        
@app.route('/edit-blog/<int:id>/', methods=['GET', 'POST'])
def edit_blog(id):
    if request.method == 'POST':
        blogPost = request.form
        title = blogPost['title']
        body = blogPost['body']
        cur = mysql.connection.cursor()
        cur.execute("UPDATE blog SET title = %s, body = %s WHERE blogid = %s", (title, body, id))
        mysql.connection.commit()
        cur.close()
        flash('Blog post has been successfully updated!', 'success')
        return redirect('/blogs/{}'.format(id))
#get isteği geldiğinde blog id'sine göre veritabanından blogu çekip edit-blog.html sayfasına gönderiyoruz.
    cur = mysql.connection.cursor()
    result = cur.execute("SELECT * FROM blog WHERE blogid = {}".format(id))
    if result > 0:
        blog = cur.fetchone()
        blog_form = {}
        blog_form['title'] = blog['title']
        blog_form['body'] = blog['body']
        return render_template('edit-blog.html', blog_form=blog_form)
    
@app.route('/delete-blog/<int:id>/', methods=['POST'])
def delete_blog(id):
    cur = mysql.connection.cursor()
    cur.execute("DELETE FROM blog WHERE blogid = {}".format(id))
    mysql.connection.commit()
    cur.close()
    flash('Blog post has been successfully deleted!', 'success')
    return redirect('/my-blogs/')

@app.route('/logout/', methods=['GET'])
def logout():
    session.clear()
    flash('You have been successfully logged out!', 'success')
    return redirect('/')

if __name__ == '__main__':
    app.run()