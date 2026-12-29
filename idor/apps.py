from flask import Flask, request, jsonify
from database import get_db
from functools import wraps

app = Flask(__name__)

TOKENS = {
    "token-sevval":1,
    "token-ahmet": 2
}

def authentication_required(func):
    @wraps(func)
    def wrapper(*args, **kwargs):
        token = request.headers.get("Authorization", "")
        if token.startswith("Bearer"):
            token = token[7:]
        
        user_id = TOKENS.get(token)
        if user_id is None:
            return jsonify({"error":"yetkisiz erişim"}), 401
        request.current_user_id = user_id
        return(func(*args, **kwargs))
    
    return wrapper

def get_owned_resource(table, resource_id):
    allowed_tables = {
        "users",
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

@app.route("/api/invoices/bulk", methods=["POST"])
@authentication_required
def get_bulk_invoices():
    data = request.get_json() or {}
    invoice_ids = data.get("invoice_ids", [])
    
    if not isinstance(invoice_ids, list) or not invoice_ids:
        return jsonify({"error": "Geçersi id"}), 400
    
    if len(invoice_ids) > 20:
        return jsonify({"error": "En fazla 20 id gönderilebilir"}), 400
    
    db = get_db()
    
    placeholders = ",".join("?" for _ in invoice_ids)
    invoices = db.execute(
        f"""SELECT * FROM invoices WHERE id IN ({placeholders}) AND owner_id = ?""",
        (*invoice_ids, request.current_user_id)
        
    ).fetchall
    
    db.close()
    return jsonify([dict(invoice) for invoice in invoices])