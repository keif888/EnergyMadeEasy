package dbid

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

func DBID() string {
	id := gonanoid.Must(8)
	return id
}

func DBHash(s any) string {
	data, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}
