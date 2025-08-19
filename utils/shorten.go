package utils

import (
	"encoding/base64"
	"fmt"
	"time"
)

func GetShortCode() string {
	fmt.Println("shortening the url")
	ts := time.Now().UnixNano()
	fmt.Println("Timestamp: ", ts)
	ts_bytes := []byte(fmt.Sprintf("%d", ts))
	key := base64.StdEncoding.EncodeToString(ts_bytes)
	fmt.Println("Base64 Encoded Key: ", key)
	key = key[:len(key)-2] // slice last two char since it's usually ==
	return key[16:]
}
