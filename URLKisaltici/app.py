from flask import Flask, request, redirect, render_template,   url_for
from shorten import createId
from flask_sqlalchemy import SQLAlchemy
import re


app = Flask(__name__)
app.config['SQLALCHEMY_TRACK_MODIFICATIONS'] = False
app.config['SQLALCHEMY_DATABASE_URI'] = 'sqlite:///db.sqlite3'

db = SQLAlchemy(app)

class Links(db.Model): #model kalıtımı kullanma sebebi, veritabanı ile etkileşim kurmak için SQLAlchemy kullanmamızdır.
    Id = db.Column(db.Integer, primary_key=True)
    link = db.Column(db.String(1000), nullable=False)
    linkId = db.Column(db.String(6), unique=True, nullable=False)
    
def AddNewLink(url):#verilen URL'yi veritabanına ekler ve oluşturulan kısa linki döndürür.
    id = createId()
    if str(Links.query.filter_by (linkId=id).first()) != "None":#first() kayıt nesnesini döndürür. Eğer kayıt yoksa None döndürür. Bu yüzden str() ile None kontrolü yapıyoruz.
        while str(Links.query.filter_by (linkId=id).first()) != "None":# if ile aynı kontrolü yapıyoruz. Eğer id veritabanında varsa yeni bir id oluşturuyoruz.
            id = createId()
    newLink = Links(link=url, linkId=id)# veritabanına eklemek için yeni bir Link nesnesi oluşturuyoruz.
    db.session.add(newLink)#sqlalchemy session ile veritabanına ekliyoruz.
    db.session.commit()
    return id

@app.route('/', defaults={'url':'URL Kisaltici'})
def home(url):
    return render_template('home.html', url=url)


@app.route('/<id>')
def redirectTo(id):
    data = Links.query.filter_by(linkId=id).first()
    return redirect(data.link)#gerçek URL'ye yönlendiriyoruz. data.link ile veritabanındaki link sütununa erişiyoruz.

@app.route('/shorten', methods=['POST', 'GET'])
def shorten():
    x = request.form.get('link')
    if x and re.search('https?://.+', x):
        x = AddNewLink(x)
        message = "Link has been successfully shortened! " + url_for("redirectTo", id=x)
        return render_template('home.html', url=message)
    else:
        message = "Please enter a valid URL!"
        return render_template('home.html', url=message)
    
    
if __name__ == '__main__':
    db.create_all()
    app.run(debug=True)
