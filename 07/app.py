from flask import Flask, render_template, request, redirect, url_for

app = Flask(__name__)

@app.route('/')
def index():
    return render_template('index.html')

#@app.route('/dashboard', methods=['POST'])
#def dashboard(uname):
#    return render_template('dashboard.html', username=username)
#    username = request.form['username']

#@app.route('/dashboard/<uname>', methods=['GET'])
#def dashboard_get(uname)->str:
#    return "Welcome to the dashboard, %s !" % uname, 200

@app.route('/dashboard/<uname>', methods=['GET'])
def dashboard(uname):
    return render_template('dashboard.html', username=uname)

@app.route('/error', methods=['GET'])
def error():
    return render_template('404.html'), 404