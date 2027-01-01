package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type VirtualNumber struct {
	Number    string    `json:"number"`
	Region    string    `json:"region"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
	Used      bool      `json:"used"`
}

type StoreItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PriceStars  int    `json:"price_stars"`
	PriceRUB    int    `json:"price_rub"`
	Type        string `json:"type"` // number888, username, nft_admin, badge
}

var (
	mu      sync.Mutex
	numbers = make(map[string]VirtualNumber)
	items   = []StoreItem{
		{ID: "num_888_1", Title: "+888 01 2345 6789", Description: "Exclusive DamonGram +888 VIP Number", PriceStars: 500, PriceRUB: 990, Type: "number888"},
		{ID: "num_888_2", Title: "+888 09 9999 0000", Description: "Diamond Tier +888 Virtual Number", PriceStars: 1200, PriceRUB: 2490, Type: "number888"},
		{ID: "usr_damon", Title: "@damon", Description: "Unique Fragment Username", PriceStars: 2500, PriceRUB: 4990, Type: "username"},
		{ID: "admin_l4", Title: "Level 4 Owner Admin NFT", Description: "Full Network Control & Admin Badge", PriceStars: 5000, PriceRUB: 9990, Type: "nft_admin"},
		{ID: "badge_red", Title: "DamonGram Red Verified Badge", Description: "Official Crimson Verified Checkmark", PriceStars: 300, PriceRUB: 590, Type: "badge"},
	}
)

func main() {
	mux := http.NewServeMux()

	// Serve Mini App Frontend
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(miniAppHTML))
	})

	// API: Generate Virtual Number for DamonGram registration (+1, +222)
	mux.HandleFunc("/api/generate-number", func(w http.ResponseWriter, r *http.Request) {
		region := r.URL.Query().Get("region")
		if region == "" {
			region = "+1"
		}
		// generate random 4-digit code
		code := fmt.Sprintf("%04d", time.Now().UnixNano()%10000)
		randNum := fmt.Sprintf("%s%07d", region, time.Now().UnixNano()%10000000)

		mu.Lock()
		numbers[randNum] = VirtualNumber{
			Number:    randNum,
			Region:    region,
			Code:      code,
			CreatedAt: time.Now(),
			Used:      false,
		}
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w.Encode(map[string]interface{}{
			"success": true,
			"number":  randNum,
			"code":    code,
			"message": "Use this number to register in DamonGram. Your verification code is " + code,
		}))
	})

	// API: List Store Items (+888, NFTs, Badges)
	mux.HandleFunc("/api/store", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w.Encode(items))
	})

	// API: Buy item (redirects / handles payment info for @seanxdamon)
	mux.HandleFunc("/api/buy", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ItemID string `json:"item_id"`
			Method string `json:"method"` // stars or rub
			User   string `json:"user"`
		}
		json.NewDecoder(r.Body).Decode(&req)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w.Encode(map[string]interface{}{
			"success":      true,
			"payment_link": "https://t.me/seanxdamon?text=Buy%20" + req.ItemID + "%20via%20" + req.Method,
			"instructions": "Contact @seanxdamon with payment receipt to claim your asset.",
		}))
	})

	log.Println("DamonGram Mini App server started on :8090")
	http.ListenAndServe(":8090", mux)
}

const miniAppHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>DamonGram Mini App</title>
    <script src="https://telegram.org/js/telegram-web-app.js"></script>
    <style>
        :root { --bg: #1B070C; --card: #2A0A12; --red: #E53935; --text: #FFF0F2; --muted: #C79AA1; }
        body { background: var(--bg); color: var(--text); font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 0; padding: 16px; }
        h1, h2 { text-align: center; color: var(--red); }
        .card { background: var(--card); border-radius: 16px; padding: 16px; margin-bottom: 16px; border: 1px solid #4A1822; box-shadow: 0 4px 20px rgba(0,0,0,0.5); }
        button { background: var(--red); color: white; border: none; padding: 12px 20px; border-radius: 12px; font-weight: bold; width: 100%; cursor: pointer; font-size: 16px; transition: 0.2s; }
        button:active { transform: scale(0.98); background: #C62828; }
        select, input { width: 100%; padding: 12px; border-radius: 10px; background: #1B070C; border: 1px solid #5A2530; color: white; margin-bottom: 10px; font-size: 16px; box-sizing: border-box; }
        .item { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; padding-bottom: 12px; border-bottom: 1px solid #3A121C; }
        .badge { background: #E53935; color: white; padding: 4px 8px; border-radius: 6px; font-size: 12px; }
        #code-box { font-size: 24px; text-align: center; letter-spacing: 4px; color: #7ED08C; font-weight: bold; margin-top: 10px; }
    </style>
</head>
<body>
    <h1>🔥 DamonGram Hub</h1>
    
    <div class="card">
        <h2>📱 Виртуальный номер (+1, +222)</h2>
        <p style="color: var(--muted); text-align: center; font-size: 14px;">Получите номер для регистрации в DamonGram</p>
        <select id="region">
            <option value="+1">🇺🇸 США (+1)</option>
            <option value="+222">🌍 Междунар (+222)</option>
        </select>
        <button onclick="generateNumber()">Получить номер</button>
        <div id="result"></div>
    </div>

    <div class="card">
        <h2>💎 Fragment Store (+888, NFTs, Статусы)</h2>
        <div id="store-list">Загрузка товаров...</div>
    </div>

    <script>
        const tg = window.Telegram.WebApp;
        tg.expand();

        async function generateNumber() {
            const region = document.getElementById('region').value;
            const res = await fetch('/api/generate-number?region=' + encodeURIComponent(region));
            const data = await res.json();
            document.getElementById('result').innerHTML = `
                <p style="margin-top:10px;">Ваш номер: <b>${data.number}</b></p>
                <p>Код подтверждения:</p>
                <div id="code-box">${data.code}</div>
            `;
            tg.HapticFeedback.notificationOccurred('success');
        }

        async function loadStore() {
            const res = await fetch('/api/store');
            const items = await res.json();
            let html = '';
            items.forEach(item => {
                html += `
                    <div class="item">
                        <div>
                            <b>${item.title}</b><br><small style="color:var(--muted);">${item.description}</small>
                        </div>
                        <div>
                            <span class="badge">⭐ ${item.price_stars} / 🇷🇺 ${item.price_rub}₽</span>
                            <button style="margin-top:6px; padding:6px 12px; font-size:14px;" onclick="buyItem('${item.id}')">Купить</button>
                        </div>
                    </div>
                `;
            });
            document.getElementById('store-list').innerHTML = html;
        }

        async function buyItem(itemId) {
            const res = await fetch('/api/buy', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({item_id: itemId, method: 'stars'})
            });
            const data = await res.json();
            tg.openTelegramLink(data.payment_link);
        }

        loadStore();
    </script>
</body>
</html>
`
