package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	userAgent string = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) "
	apiURL    string = "https://api.vrchat.cloud/api/1"
)

func readCode() string {
	fmt.Print("Enter the 2FA code: ")
	r := bufio.NewReader(os.Stdin)
	s, _ := r.ReadString('\n')
	return strings.TrimSpace(s)
}

func sendCode(authValue string) {
	code := readCode()
	body := []byte(`{"code":"` + code + `"}`)
	req, err := http.NewRequest("POST", apiURL+"/auth/twofactorauth/emailotp/verify", bytes.NewBuffer(body))
	if err != nil {
		fmt.Println("auth req error", err)
		return
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", authValue)

	http.DefaultClient.Do(req)
}

func main() {
	username := os.Getenv("VRCHAT_USERNAME")
	password := os.Getenv("VRCHAT_PASSWORD")

	if username == "" || password == "" {
		fmt.Println("username or password is empty")
		return
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		fmt.Println("jar error:", err)
	}
	client := &http.Client{Jar: jar, Timeout: 15 * time.Second}

	u, err := url.Parse(apiURL + "/auth/user")
	if err != nil {
		fmt.Println("url parse error:", err)
		return
	}

	req, err := http.NewRequest("GET", u.String(), nil) //  u.stringはURLを文字列で返す
	if err != nil {
		fmt.Println("auth/user req error:", err)
		return
	}
	req.SetBasicAuth(username, password)
	req.Header.Set("User-Agent", userAgent)
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("auth/user res error:", err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		fmt.Println("login error:", res.StatusCode, res.Status)
		return
	}

	for _, cookie := range client.Jar.Cookies(u) {
		if cookie.Name == "auth" {
			sendCode(cookie.Value)
			return
		}
	}
}

