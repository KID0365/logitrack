package utils

import (
	"crypto/rand"
	"fmt"
	"time"
)

// GenerateTrackingNo 生成物流单号。
// 示例：LT20260718A1B2C3D4E5F6
func GenerateTrackingNo() (string, error) {
	randomBytes := make([]byte, 6)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate random tracking bytes: %w", err)
	}

	trackingNo := fmt.Sprintf(
		"LT%s%X",
		time.Now().Format("20060102"),
		randomBytes,
	)

	return trackingNo, nil
}
