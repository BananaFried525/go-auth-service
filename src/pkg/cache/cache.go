package cacheUtil

import "fmt"

func GetPrefix() string {
	return "AUTH"
}

func GenerateTokenKey(role string, sessionID string, id string) string {
	return fmt.Sprintf("%s:%s:%s:%s", GetPrefix(), role, sessionID, id)
}
