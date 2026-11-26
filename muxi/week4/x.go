package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type User struct {
	Username string `json:"Username"`
	Nickname string `json:"Nickname"`
	Password string `json:"Password"`
	Email    string `json:"Email"`
} //用户信息

var session = map[string]string{} //cookie
var users = map[string]User{}
var mu sync.Mutex

// 注册
func register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "请使用 POST 请求", http.StatusMethodNotAllowed)
		return
	}

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "JSON 格式错误", http.StatusBadRequest)
		return
	}

	if user.Username == "" || user.Password == "" {
		http.Error(w, "用户名和密码不能为空", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, exists := users[user.Username]; exists {
		http.Error(w, "用户名已经注册", http.StatusConflict)
		return
	}

	users[user.Username] = user

	fmt.Fprintln(w, "注册成功")
}

// 改密码
func resetkey(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "login first!", http.StatusInternalServerError)
		return
	}
	var newkey struct {
		Username string `json:"Username"`
		Password string `json:"Password"`
	}
	err = json.NewDecoder(r.Body).Decode(&newkey)
	if err != nil {
		panic(err)
	}
	username, status := session[cookie.Value]

	if !status {
		http.Error(w, "login time out!Try again", http.StatusInternalServerError)
		return
	}
	if newkey.Username != username {
		http.Error(w, "wrong username,please login right account", http.StatusUnauthorized)
		return
	}
	if _, ex := users[newkey.Username]; !ex {
		http.Error(w, "You haven't register", http.StatusInternalServerError)
		return
	}
	//改密码ing
	var newuser User
	newuser = users[username]
	newuser.Password = newkey.Password
	newuser.Username = newkey.Username
	users[username] = newuser

	fmt.Fprint(w, "reset password OK!")
}

// 改邮箱和昵称
func resets(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "login first!", http.StatusInternalServerError)
		return
	}
	var newkey struct {
		Username string `json:"Username"`
		Email    string `json:"Email"`
		Nickname string `json:"Nickname"`
	}
	err = json.NewDecoder(r.Body).Decode(&newkey)
	if err != nil {
		panic(err)
	}
	username, status := session[cookie.Value]
	if !status {
		http.Error(w, "login time out!Try again", http.StatusInternalServerError)
		return
	}
	if newkey.Username != username {
		http.Error(w, "wrong username,please login right account", http.StatusUnauthorized)
		return
	}
	if _, ex := users[newkey.Username]; !ex {
		http.Error(w, "You haven't register", http.StatusInternalServerError)
		return
	}
	//修改ing
	var newuser User
	newuser = users[username]
	newuser.Email = newkey.Email
	newuser.Username = newkey.Username
	newuser.Nickname = newkey.Nickname
	users[username] = newuser

	fmt.Fprint(w, "reset Nickname and Email OK!")
}

// 登录
func login(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	var in User
	err := json.NewDecoder(r.Body).Decode(&in)
	if err != nil {
		panic(err)
	}
	user, ex := users[in.Username]
	if !ex || user.Password != in.Password {
		http.Error(w, "wrong", http.StatusBadRequest)
		return
	}

	//token
	tokenmake := make([]byte, 32)
	_, err = rand.Read(tokenmake)
	if err != nil {
		http.Error(w, "can't", http.StatusInternalServerError)
		return
	}

	token := hex.EncodeToString(tokenmake)
	session[token] = in.Username

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})

	fmt.Fprintln(w, "登录成功")
}

// 查看
func me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Getmethod please", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "please login first", http.StatusUnauthorized)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	usern, ex := session[cookie.Value]
	if !ex {
		http.Error(w, "登录无效", http.StatusUnauthorized)
		return
	}
	fmt.Fprintf(w, "now login is:%s\nThe Nickname is %s\nThe Email is %s", usern, users[usern].Nickname, users[usern].Email)
}

func main() {
	http.HandleFunc("/register", register)
	http.HandleFunc("/login", login)
	http.HandleFunc("/resetkey", resetkey)
	http.HandleFunc("/me", me)
	http.HandleFunc("/resets", resets)
	fmt.Println("x")
	http.ListenAndServe(":8080", nil)

}
