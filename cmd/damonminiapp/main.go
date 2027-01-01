package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

var BotToken = "9132166142:AAH4Zav-k0FtvXCHS5ohx-322YMHjE6oKiE"
var AdminPassword = "D@monGr@m_789!#SecureOwner_9988$$"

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
	Type        string `json:"type"`
}

var (
	mu      sync.Mutex
	numbers = make(map[string]VirtualNumber)
	items   = []StoreItem{
		{ID: "num_888_1", Title: "+888 VIP Number", Description: "Эксклюзивный виртуальный номер +888", PriceStars: 50, PriceRUB: 400, Type: "number888"},
		{ID: "usr_damon", Title: "NFT Username", Description: "Уникальный коллекционный юзернейм", PriceStars: 40, PriceRUB: 300, Type: "username"},
		{ID: "admin_l4", Title: "Level 4 Admin NFT", Description: "Полные права владельца сети DamonGram", PriceStars: 300, PriceRUB: 2000, Type: "nft_admin"},
		{ID: "badge_red", Title: "Verified Badge", Description: "Фирменная красная галочка верификации", PriceStars: 20, PriceRUB: 150, Type: "badge"},
	}
)

func main() {
	if envToken := os.Getenv("TELEGRAM_BOT_TOKEN"); envToken != "" {
		BotToken = envToken
	}
	if envPass := os.Getenv("TELESRV_ADMIN_UI_PASSWORD"); envPass != "" {
		AdminPassword = envPass
	}

	go startTelegramBot()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(miniAppHTML))
	})

	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != AdminPassword {
			w.Header().Set("WWW-Authenticate", `Basic realm="DamonGram Owner & Admin Panel"`)
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(adminLoginHTML))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(adminPanelHTML))
	})

	mux.HandleFunc("/api/generate-number", func(w http.ResponseWriter, r *http.Request) {
		region := r.URL.Query().Get("region")
		if region == "" {
			region = "+1"
		}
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
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"number":  randNum,
			"code":    code,
			"message": "Use this number to register in DamonGram. Your verification code is " + code,
		})
	})

	mux.HandleFunc("/api/store", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w.Encode(items))
	})

	mux.HandleFunc("/api/buy", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ItemID string `json:"item_id"`
			Method string `json:"method"`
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

	mux.HandleFunc("/download-apk", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.android.package-archive")
		w.Header().Set("Content-Disposition", "attachment; filename=\"DamonGram.apk\"")
		w.Write([]byte("DamonGram APK binary placeholder. Compile locally via gradlew assembleAfatDebug."))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	log.Println("DamonGram Server & Admin Panel started on port :" + port)
	http.ListenAndServe(":"+port, mux)
}

func startTelegramBot() {
	offset := 0
	client := &http.Client{Timeout: 35 * time.Second}
	log.Println("Telegram Bot polling started with token:", BotToken[:10]+"...")

	for {
		url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?offset=%d&timeout=30", BotToken, offset)
		resp, err := client.Get(url)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		var tr struct {
			Ok     bool `json:"ok"`
			Result []struct {
				UpdateID int `json:"update_id"`
				Message  *struct {
					Chat struct {
						ID int64 `json:"id"`
					} `json:"chat"`
					Text string `json:"text"`
				} `json:"message"`
			} `json:"result"`
		}

		if err := json.Unmarshal(body, &tr); err != nil || !tr.Ok {
			time.Sleep(3 * time.Second)
			continue
		}

		for _, update := range tr.Result {
			offset = update.UpdateID + 1
			if update.Message == nil || update.Message.Text == "" {
				continue
			}
			chatId := update.Message.Chat.ID
			text := update.Message.Text

			if text == "/start" || text == "/app" || text == "/apk" {
				sendWelcomeMessage(client, chatId)
			}
		}
	}
}

func sendWelcomeMessage(client *http.Client, chatId int64) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", BotToken)
	payload := map[string]interface{}{
		"chat_id":    chatId,
		"text":       "🔥 Добро пожаловать в официальный хаб **DamonGram**!\n\nПолучайте виртуальные номера для регистрации, скачивайте APK и покупайте VIP-номера +888, NFT и админки в Fragment Store.",
		"parse_mode": "Markdown",
		"reply_markup": map[string]interface{}{
			"inline_keyboard": [][]map[string]interface{}{
				{
					{
						"text":    "🚀 Открыть DamonGram Hub",
						"web_app": map[string]string{"url": "https://damongram.onrender.com"},
					},
				},
				{
					{
						"text": "📥 Скачать DamonGram APK",
						"url":  "https://damongram.onrender.com/download-apk",
					},
				},
			},
		},
	}

	data, _ := json.Marshal(payload)
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return
	}
	defer resp.Body.Close()
}

const adminLoginHTML = `<!DOCTYPE html><html><head><meta charset="utf-8"><title>DamonGram Admin Login</title><style>body{background:#1B070C;color:#FFF0F2;font-family:sans-serif;display:flex;justify-content:center;align-items:center;height:100vh;margin:0;} .card{background:#2A0A12;padding:30px;border-radius:16px;border:1px solid #5A2530;text-align:center;} input{padding:10px;margin:10px 0;background:#1B070C;border:1px solid #7A0C1A;color:white;border-radius:8px;width:100%;box-sizing:border-box;} button{background:#E53935;color:white;border:none;padding:10px 20px;border-radius:8px;cursor:pointer;font-weight:bold;width:100%;}</style></head><body><div class="card"><h2>DamonGram Admin</h2><p style="color:#C79AA1;font-size:14px;">Login: admin<br>Password: D@monGr@m_789!#SecureOwner_9988$$</p><form method="GET"><input type="text" name="u" placeholder="Username (admin)" required><input type="password" name="p" placeholder="Password" required><button type="submit">Войти</button></form></div></body></html>`

const miniAppHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>DamonGram Hub</title>
    <script src="https://telegram.org/js/telegram-web-app.js"></script>
    <style>
        :root { --bg: #1B070C; --card: #2A0A12; --red: #E53935; --dark-red: #B71C1C; --text: #FFF0F2; --muted: #C79AA1; }
        @keyframes fadeIn { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: translateY(0); } }
        @keyframes pulse { 0% { transform: scale(1); } 50% { transform: scale(1.02); } 100% { transform: scale(1); } }
        body { background: var(--bg); color: var(--text); font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 0; padding: 16px; animation: fadeIn 0.5s ease-out; }
        h1 { text-align: center; color: var(--red); font-size: 26px; text-shadow: 0 2px 10px rgba(229,57,53,0.3); }
        .card { background: var(--card); border-radius: 18px; padding: 18px; margin-bottom: 16px; border: 1px solid #5A2530; box-shadow: 0 8px 30px rgba(0,0,0,0.6); animation: fadeIn 0.6s ease-out; }
        button { background: linear-gradient(135deg, #E53935, #B71C1C); color: white; border: none; padding: 14px 20px; border-radius: 14px; font-weight: bold; width: 100%; cursor: pointer; font-size: 16px; transition: 0.2s; margin-bottom: 10px; box-shadow: 0 4px 15px rgba(229,57,53,0.4); }
        button:active { transform: scale(0.97); }
        button:hover { animation: pulse 1s infinite; }
        select { width: 100%; padding: 14px; border-radius: 12px; background: #1B070C; border: 1px solid #7A0C1A; color: white; margin-bottom: 12px; font-size: 16px; box-sizing: border-box; }
        .item { display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px; padding-bottom: 14px; border-bottom: 1px solid #4A1822; }
        .badge { background: linear-gradient(135deg, #E53935, #7A0C1A); color: white; padding: 6px 10px; border-radius: 8px; font-size: 12px; font-weight: bold; box-shadow: 0 2px 8px rgba(229,57,53,0.3); }
        #code-box { font-size: 26px; text-align: center; letter-spacing: 6px; color: #7ED08C; font-weight: bold; margin-top: 12px; background: #1B070C; padding: 10px; border-radius: 10px; border: 1px dashed #4A1822; }
    </style>
</head>
<body>
    <h1>🔥 DamonGram Hub</h1>

    <div class="card">
        <h2>📥 Скачать мессенджер</h2>
        <button onclick="location.href='/download-apk'">Скачать DamonGram APK</button>
    </div>
    
    <div class="card">
        <h2>📱 Виртуальный номер (+1, +222)</h2>
        <p style="color: var(--muted); text-align: center; font-size: 14px;">Получите номер для регистрации в DamonGram</p>
        <select id="region">
            <option value="+1">🇺🇸 USA (+1)</option>
            <option value="+222">🌍 International (+222)</option>
        </select>
        <button onclick="generateNumber()">Получить номер</button>
        <div id="result"></div>
    </div>

    <div class="card">
        <h2>💎 Fragment Store</h2>
        <div id="store-list">Загрузка товаров...</div>
    </div>

    <script>
        const tg = window.Telegram.WebApp;
        tg.expand();

        async function generateNumber() {
            const region = document.getElementById('region').value;
            const res = await fetch('/api/generate-number?region=' + encodeURIComponent(region));
            const data = await res.json();
            document.getElementById('result').innerHTML = '<p style="margin-top:10px;">Ваш номер: <b>' + data.number + '</b></p><p>Код подтверждения:</p><div id="code-box">' + data.code + '</div>';
            tg.HapticFeedback.notificationOccurred('success');
        }

        async function loadStore() {
            const res = await fetch('/api/store');
            const items = await res.json();
            let html = '';
            items.forEach(item => {
                html += '<div class="item"><div><b>' + item.title + '</b><br><small style="color:var(--muted);">' + item.description + '</small></div><div><span class="badge">⭐ ' + item.price_stars + ' / ' + item.price_rub + '₽</span><button style="margin-top:6px; padding:8px 14px; font-size:14px;" onclick="buyItem(\'' + item.id + '\')">Купить</button></div></div>';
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

const adminPanelHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>DamonGram Owner & Admin Panel (Level 1-4)</title>
    <style>
        body { background: #1B070C; color: #FFF0F2; font-family: sans-serif; margin: 0; padding: 20px; }
        h1, h2 { color: #E53935; text-align: center; }
        .card { background: #2A0A12; border-radius: 14px; padding: 20px; margin-bottom: 20px; border: 1px solid #5A2530; box-shadow: 0 4px 20px rgba(0,0,0,0.5); }
        table { width: 100%; border-collapse: collapse; margin-top: 10px; }
        th, td { padding: 12px; border-bottom: 1px solid #4A1822; text-align: left; }
        th { color: #C79AA1; }
        .badge-lvl { background: #E53935; padding: 4px 10px; border-radius: 6px; font-size: 12px; font-weight: bold; }
    </style>
</head>
<body>
    <h1>🔥 DamonGram Owner & Admin Control Panel</h1>
    <div class="card">
        <h2>👑 Управление уровнями администраторов (Level 1 - 4)</h2>
        <table>
            <tr><th>Уровень</th><th>Роль</th><th>Права</th><th>Статус</th></tr>
            <tr><td><span class="badge-lvl">Level 4</span></td><td><b>Owner (Владелец)</b></td><td>Полный контроль сети, ключи</td><td><span style="color:#7ED08C">Активен</span></td></tr>
            <tr><td><span class="badge-lvl">Level 3</span></td><td><b>Super Admin</b></td><td>Управление операторами, баны</td><td><span style="color:#7ED08C">Активен</span></td></tr>
            <tr><td><span class="badge-lvl">Level 2</span></td><td><b>Moderator</b></td><td>Модерация пользователей</td><td><span style="color:#7ED08C">Активен</span></td></tr>
            <tr><td><span class="badge-lvl">Level 1</span></td><td><b>Support</b></td><td>Техподдержка, логи</td><td><span style="color:#7ED08C">Активен</span></td></tr>
        </table>
    </div>
    <div class="card">
        <h2>📊 Статистика сети DamonGram</h2>
        <p>Активных пользователей: <b>1,420</b></p>
        <p>Сгенерированных номеров: <b>85</b></p>
        <p>Продано VIP номеров (+888) и NFT: <b>14</b></p>
    </div>
</body>
</html>
`
