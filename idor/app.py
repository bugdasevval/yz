from flask import Flask, request, jsonify
from database import get_db
from functools import wraps

app = Flask(__name__)

TOKENS = {
    "token-sevval": 1,
    "token-ahmet": 2,
    "token-admin": 3
}


# Authentication kontrolü
def authentication_required(func):
    @wraps(func) # orijinal fonksiyonun isminin korunması için.
    def wrapper(*args, **kwargs):
        token = request.headers.get("Authorization", "")

        if token.startswith("Bearer "):
            token = token[7:]

        user_id = TOKENS.get(token)

        if user_id is None:
            return jsonify({"error": "Unauthorized"}), 401

        request.current_user_id = user_id #Kullanıcı ID'ni request nesnesine ekliyoruz, böylece diğer fonksiyonlar bu ID'yi kullanabilir.
        return func(*args, **kwargs)

    return wrapper

def is_admin():
    db = get_db()

    user = db.execute(
        "SELECT role FROM users WHERE id = ?",
        (request.current_user_id,)
).fetchone()#ilk satırdaki sorgu ile kullanıcının rolünü alıyoruz. Eğer kullanıcı admin ise, user değişkeni None olmayacak ve rolü "admin" olacaktır.

    db.close()

    return user is not None and user["role"] == "admin"


def get_owned_resource(table, resource_id):
    # Tablo isimleri yalnızca geliştiricinin belirlediği
    # sabit allowlist üzerinden kullanılmalı.
    allowed_tables = {
        "invoices",
        "orders",
        "documents"
    }

    if table not in allowed_tables:
        return None

    db = get_db()

    resource = db.execute(
        f"SELECT * FROM {table} WHERE id = ? AND owner_id = ?",
        (resource_id, request.current_user_id)
    ).fetchone()

    db.close()

    return resource


@app.route("/")
def home():
    return jsonify({
        "lab": "AccessControl IDOR Lab",
        "version": "2.0",
        "status": "running"
})


# Kullanıcının kendi profilini görüntülemesi
@app.route("/api/me")
@authentication_required
def my_profile():
    db = get_db()

    user = db.execute(
        "SELECT id, username, role FROM users WHERE id = ?",
        (request.current_user_id,)
    ).fetchone()

    db.close()

    return jsonify(dict(user))




@app.route("/api/invoices/<int:invoice_id>")
@authentication_required
def get_invoice(invoice_id):

    invoice = get_owned_resource(
        "invoices",
        invoice_id
    )

    if invoice is None:
        return jsonify({
            "error": "Invoice not found or access denied"
        }), 404

    return jsonify(dict(invoice))
@app.route("/api/orders/<int:order_id>")
@authentication_required
def get_order(order_id):

    order = get_owned_resource(
        "orders",
        order_id
    )

    if order is None:
        return jsonify({
            "error": "Order not found or access denied"
        }), 404

    return jsonify(dict(order))


# IDOR - Order değiştirme

@app.route("/api/orders/<int:order_id>", methods=["PATCH"])
@authentication_required
def update_order(order_id):

    data = request.get_json() or {}

    if "delivery_address" not in data:
        return jsonify({
            "error": "Missing delivery_address"
        }), 400

    db = get_db()

    cursor = db.execute(
        """
        UPDATE orders
        SET delivery_address = ?
      WHERE id = ? AND owner_id = ?
        """,
        (
            data["delivery_address"],
            order_id,
            request.current_user_id
        )
    )

    db.commit()
    db.close()

    if cursor.rowcount == 0:
        return jsonify({
            "error": "Order not found or access denied"
        }), 404

    return jsonify({
        "message": "Order updated successfully"
    })


# IDOR - Document görüntüleme

@app.route("/api/documents/<int:document_id>")
@authentication_required
def get_document(document_id):

    document = get_owned_resource(
        "documents",
        document_id
    )

    if document is None:
        return jsonify({
            "error": "Document not found or access denied"
        }), 404

    return jsonify(dict(document))
@app.route(
    "/api/documents/<int:document_id>",
    methods=["DELETE"]
)
@authentication_required
def delete_document(document_id):

    db = get_db()

    cursor = db.execute(
        """
        DELETE FROM documents
        WHERE id = ? AND owner_id = ?
        """,
        (
            document_id,
            request.current_user_id
        )
    )

    db.commit()
    db.close()

    if cursor.rowcount == 0:
        return jsonify({
            "error": "Document not found or access denied"
        }), 404

    return jsonify({
        "message": "Document deleted successfully"
    })


if __name__ == "__main__":app.run(
        host="127.0.0.1",
        port=5000,
        debug=False
    )
