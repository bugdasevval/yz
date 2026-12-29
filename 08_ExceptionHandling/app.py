from flask import Flask, render_template, redirect, request, url_for
app = Flask(__name__)

@app.route('/', methods=["POST", "GET"])
def index():
    try:
        10/0
    except ZeroDivisionError:
        return "something went wrong, please try again later", +str(err)
    except:
        #return redirect("error")
        return "we dunno what happened, please try again later"
    
@app.route('/error', methods=["GET"])
def error():
    return render_template('error.html')

@app.route('/notfound', methods=["GET"])
def notfound():
    return "", 500

if __name__ == '__main__':
    app.run()