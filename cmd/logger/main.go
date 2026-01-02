package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	token := os.Getenv("VRC_AUTH_TOKEN")
	url := "wss://pipeline.vrchat.cloud/?authToken=" + token

	execPath, err := os.Executable()
	if err != nil {
		log.Fatal("Executable err:", err)
	}
	baseDir := filepath.Dir(execPath)
	logDir := filepath.Join(baseDir, "logs")
	readyDir := filepath.Join(logDir, "ready")
	err = os.MkdirAll(logDir, 0755)
	if err != nil {
		log.Fatal("Making logDir err:", err)
	}
	err = os.MkdirAll(readyDir, 0755)
	if err != nil {
		log.Fatal("Making readyDir err:", err)
	}

	hourKey := time.Now().Format("20060102_15")
	fileName := fmt.Sprintf("vrchat_ws_%s.ndjson", hourKey)
	fdir := filepath.Join(logDir, fileName)
	readyFile := filepath.Join(readyDir, fileName)
	f, err := os.Create(fdir)
	if err != nil {
		log.Fatal("Create fdir err:", err)
	}
	defer f.Close()

	h := http.Header{}
	h.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36")

	for {
		conn, resp, err := websocket.DefaultDialer.Dial(url, h)
		if err != nil {
			if resp != nil {
				log.Printf("dial error: %v (status=%d)", err, resp.StatusCode)
			} else {
				log.Printf("dial error: %v (no response)", err)
			}
			time.Sleep(2 * time.Second)
			continue
		}
		fmt.Println("Connected!")

		// ここからメッセージ無限受信編
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Println("read error:", err)
				break
			}

			nowKey := time.Now().Format("20060102_15")
			if nowKey != hourKey {
				oldName := fdir
				f.Close()
				err = os.Rename(oldName, readyFile)
				if err != nil {
					log.Println("rename err:", err)
				}
				fileName = fmt.Sprintf("vrchat_ws_%s.ndjson", nowKey)
				fdir = filepath.Join(logDir, fileName)
				readyFile = filepath.Join(readyDir, fileName)
				f, err = os.Create(fdir)
				if err != nil {
					log.Fatal("Create new fdir err:", err)
				}
				hourKey = nowKey
			}
			// fmt.Printf("Received: %s\n", message)
			_, err = f.Write(append(message, '\n'))
			if err != nil {
				log.Fatal("file write err:", err)
			}
		}

		err = conn.Close()
		if err != nil {
			log.Println("close conn err:", err)
		}
		time.Sleep(2 * time.Second)
		fmt.Println("Reconnecting...")
	}
}
