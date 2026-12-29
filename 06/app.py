from flask import Flask, render_template, request, redirect, url_for

app = Flask(__name__)

@app.route('/', methods=["GET"])
def index():
    return "hello world"

@app.route("/login/<name>/<password>", methods=["GET", "POST"])
def login(name, password):

    if request.method == "GET":
        return render_template(
            "login.html",
            name=name,
            password=password
        )

    elif request.method == "POST":
        if name == "sevval" and password == "1234":
            return redirect(url_for("admin"))
        else:
            abort(401)
        
@app.route('/admin')
def admin():
    return "welcome admin"

if __name__ == '__main__':
    app.run()