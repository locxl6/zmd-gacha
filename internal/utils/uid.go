package utils

import "math/rand"

// 生成随机10位UID
func GenerateUID() uint {
	// 生成一个随机数，范围在1000000001到1999999999
	return 1000000001 + uint(rand.Intn(999999998))
}
