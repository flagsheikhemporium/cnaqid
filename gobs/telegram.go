// free signals: https://194-242-56-10.sslip.io/m/gh
// Copyright (c) 2025 BVK Chaitanya

package gobs

type TelegramState struct {
	LastUpdateID int

	UserChatIDMap map[string]int64
}
