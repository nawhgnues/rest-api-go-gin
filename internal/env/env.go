package env

import (
	"os"      // 환경 변수 접근을 위한 패키지
	"strconv" // 문자열을 기본 타입(정수, 불리언 등)으로 변환하기 위한 패키지
)

func GetEnvString(key, defaultValue string) string {
	// os.LookupEnv(key)를 사용하여 환경 변수를 조회
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultValue
}

func GetEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}

	return defaultValue
}
