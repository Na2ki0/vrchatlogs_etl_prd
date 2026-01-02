package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
)

var bucketName string

func mustGetBucket() string {
	b := os.Getenv("GCS_BUCKET_NAME")
	if b == "" {
		log.Fatal("GCS_BUCKET_NAME is not set")
	}
	return b
}

func uploadToGCS(localPath string) error {
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		log.Println("NewClient err:", err)
		return err
	}
	defer client.Close()

	f, err := os.Open(localPath)
	if err != nil {
		log.Println("Open localPath err:", err)
		return err
	}
	defer f.Close()

	base := filepath.Base(localPath)
	name := strings.TrimSuffix(base, ".ndjson")
	parts := strings.Split(name, "_")
	key := parts[2] + "_" + parts[3]
	t, err := time.Parse("20060102_15", key)
	if err != nil {
		log.Println("time parse err:", err)
		return err
	}
	objPath := fmt.Sprintf("vrchat/ndjson/%04d/%02d/%02d/%s",
		t.Year(), int(t.Month()), t.Day(), base)

	w := client.Bucket(bucketName).Object(objPath).NewWriter(ctx)
	written, err := io.Copy(w, f)
	if err != nil {
		log.Println("copy err:", err)
		return err
	}
	if written != 0 {
		log.Printf("write %d byte", written)
	}
	return w.Close()
}

func main() {
	bucketName = mustGetBucket()
	execPath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	baseDir := filepath.Dir(execPath)
	logDir := filepath.Join(baseDir, "logs")
	readyDir := filepath.Join(logDir, "ready")
	sentDir := filepath.Join(logDir, "sent")
	err = os.MkdirAll(sentDir, 0755)
	if err != nil {
		log.Fatal("Mkdir sentDir err:", err)
	}

	entries, err := os.ReadDir(readyDir)
	if err != nil {
		log.Fatal("readDir err:", err)
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		fullPath := filepath.Join(readyDir, name)
		fmt.Println("found:", fullPath)

		err := uploadToGCS(fullPath)
		if err != nil {
			log.Fatal("upload err:", err)
		}
		err = os.Rename(fullPath, filepath.Join(sentDir, name))
		if err != nil {
			log.Fatal("rename to sentDir err:", err)
		}
	}

}
