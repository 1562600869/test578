package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Item struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Quantity  int       `json:"quantity"`
	Unit      string    `json:"unit"`
	Purchased bool      `json:"purchased"`
	Buyer     string    `json:"buyer"`
	CreatedAt time.Time `json:"created_at"`
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./shopping.db")
	if err != nil {
		panic(err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		unit TEXT NOT NULL,
		purchased BOOLEAN DEFAULT 0,
		buyer TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err = db.Exec(createTable)
	if err != nil {
		panic(err)
	}
}

func getPurchasedCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM items WHERE purchased = 1").Scan(&count)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]int{"count": count})
}

func getItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	rows, err := db.Query("SELECT id, name, quantity, unit, purchased, buyer, created_at FROM items ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var item Item
		err := rows.Scan(&item.ID, &item.Name, &item.Quantity, &item.Unit, &item.Purchased, &item.Buyer, &item.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		items = append(items, item)
	}

	json.NewEncoder(w).Encode(items)
}

func addItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var item Item
	err := json.NewDecoder(r.Body).Decode(&item)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO items (name, quantity, unit) VALUES (?, ?, ?)",
		item.Name, item.Quantity, item.Unit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	item.ID = int(id)
	item.Purchased = false
	item.Buyer = ""
	item.CreatedAt = time.Now()

	json.NewEncoder(w).Encode(item)
}

func purchaseItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/api/purchase/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var data struct {
		Buyer string `json:"buyer"`
	}
	err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	runes := []rune(data.Buyer)
	if len(runes) > 20 {
		http.Error(w, "购买人名字最多20字", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE items SET purchased = 1, buyer = ? WHERE id = ?", data.Buyer, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func clearPurchased(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "DELETE" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	_, err := db.Exec("DELETE FROM items WHERE purchased = 1")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func serveHTML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>共享购物清单</title>
    <style>
        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
            background: #f5f5f5;
        }
        h1 {
            text-align: center;
            color: #333;
            margin-bottom: 20px;
        }
        .add-form {
            background: white;
            padding: 20px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            margin-bottom: 20px;
        }
        .form-row {
            display: flex;
            gap: 10px;
            margin-bottom: 10px;
        }
        input {
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 5px;
            font-size: 16px;
        }
        input[name="name"] {
            flex: 2;
        }
        input[name="quantity"] {
            flex: 1;
        }
        input[name="unit"] {
            flex: 1;
        }
        button {
            padding: 10px 20px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 16px;
            transition: background 0.2s;
        }
        .btn-add {
            background: #4CAF50;
            color: white;
            width: 100%;
        }
        .btn-add:hover {
            background: #45a049;
        }
        .btn-clear {
            background: #f44336;
            color: white;
            margin-bottom: 15px;
        }
        .btn-clear:hover {
            background: #d32f2f;
        }
        .items-list {
            background: white;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .item {
            padding: 15px 20px;
            border-bottom: 1px solid #eee;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .item:last-child {
            border-bottom: none;
        }
        .item.purchased {
            color: #999;
            text-decoration: line-through;
            background: #fafafa;
        }
        .item-info {
            flex: 1;
        }
        .item-name {
            font-size: 18px;
            font-weight: 500;
        }
        .item-quantity {
            color: #666;
            font-size: 14px;
        }
        .item.purchased .item-quantity {
            color: #aaa;
        }
        .buyer {
            font-size: 12px;
            color: #4CAF50;
            margin-top: 5px;
        }
        .item.purchased .buyer {
            color: #81c784;
        }
        .btn-buy {
            background: #2196F3;
            color: white;
            padding: 6px 12px;
            font-size: 14px;
        }
        .btn-buy:hover {
            background: #1976D2;
        }
        .empty {
            text-align: center;
            padding: 40px;
            color: #999;
        }
        .header-actions {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 10px;
        }
        .refresh-info {
            font-size: 12px;
            color: #999;
        }
    </style>
</head>
<body>
    <h1>🛒 共享购物清单</h1>
    
    <div class="add-form">
        <div class="form-row">
            <input type="text" name="name" placeholder="物品名称" required>
            <input type="number" name="quantity" placeholder="数量" min="1" value="1" required>
            <input type="text" name="unit" placeholder="单位" value="个" required>
        </div>
        <button class="btn-add" onclick="addItem()">添加物品</button>
    </div>

    <div class="header-actions">
        <button class="btn-clear" onclick="clearPurchased()">清空已购买</button>
        <span class="refresh-info">每30秒自动刷新</span>
    </div>

    <div class="items-list" id="itemsList">
        <div class="empty">加载中...</div>
    </div>

    <script>
        let items = [];

        async function fetchItems() {
            try {
                const res = await fetch('/api/items');
                items = await res.json();
                renderItems();
            } catch (err) {
                console.error('加载失败:', err);
            }
        }

        async function addItem() {
            const name = document.querySelector('input[name="name"]').value.trim();
            const quantity = parseInt(document.querySelector('input[name="quantity"]').value);
            const unit = document.querySelector('input[name="unit"]').value.trim();

            if (!name || !quantity || !unit) return;

            try {
                const res = await fetch('/api/items', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ name, quantity, unit })
                });
                if (res.ok) {
                    document.querySelector('input[name="name"]').value = '';
                    fetchItems();
                }
            } catch (err) {
                console.error('添加失败:', err);
            }
        }

        async function purchaseItem(id) {
            const buyer = prompt('请输入购买人姓名:');
            if (!buyer || !buyer.trim()) return;

            try {
                const res = await fetch('/api/purchase/' + id, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ buyer: buyer.trim() })
                });
                if (res.ok) {
                    fetchItems();
                }
            } catch (err) {
                console.error('标记失败:', err);
            }
        }

        async function clearPurchased() {
            try {
                const countRes = await fetch('/api/items/purchased-count');
                const countData = await countRes.json();
                const n = countData.count || 0;
                if (n === 0) {
                    alert('当前没有已购买的物品');
                    return;
                }
                if (!confirm('确认删除' + n + '件已购物品吗？此操作不可撤销')) return;

                const res = await fetch('/api/clear', { method: 'DELETE' });
                if (res.ok) {
                    fetchItems();
                }
            } catch (err) {
                console.error('清空失败:', err);
            }
        }

        function renderItems() {
            const container = document.getElementById('itemsList');
            
            if (items.length === 0) {
                container.innerHTML = '<div class="empty">暂无物品，快去添加吧！</div>';
                return;
            }

            container.innerHTML = items.map(item => {
                var cls = item.purchased ? 'item purchased' : 'item';
                var name = escapeHtml(item.name);
                var qty = item.quantity + ' ' + escapeHtml(item.unit);
                var buyerHtml = '';
                if (item.purchased && item.buyer) {
                    buyerHtml = '<div class="buyer">👤 ' + escapeHtml(item.buyer) + ' 已购买</div>';
                }
                var btn = '';
                if (!item.purchased) {
                    btn = '<button class="btn-buy" onclick="purchaseItem(' + item.id + ')">已购买</button>';
                }
                return '<div class="' + cls + '">' +
                    '<div class="item-info">' +
                        '<div class="item-name">' + name + '</div>' +
                        '<div class="item-quantity">' + qty + '</div>' +
                        buyerHtml +
                    '</div>' +
                    btn +
                '</div>';
            }).join('');
        }

        function escapeHtml(text) {
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }

        document.querySelector('input[name="name"]').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') addItem();
        });

        fetchItems();
        setInterval(fetchItems, 30000);
    </script>
</body>
</html>
	`)
}

func main() {
	initDB()
	defer db.Close()

	http.HandleFunc("/", serveHTML)
	http.HandleFunc("/api/items/purchased-count", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		getPurchasedCount(w, r)
	})
	http.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getItems(w, r)
		} else if r.Method == "POST" {
			addItem(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/purchase/", purchaseItem)
	http.HandleFunc("/api/clear", clearPurchased)

	fmt.Println("服务器启动在 http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
