package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
)

func GetBearer(r *http.Request) string {
	header := r.Header.Get("Authorization")
	return strings.ReplaceAll(header, "Bearer ", "")
}

func GenerateAccessTokenKey() (string, error) {
	accessTokenLen := 32
	b := make([]byte, accessTokenLen)
	nRead, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}
	if nRead != accessTokenLen {
		return "", fmt.Errorf("bad length")
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
