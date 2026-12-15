package service

import (
	"encoding/json"
	"slices"
	"strings"
)

const (
	SettingKeyAdminSidebarHiddenItems = "admin_sidebar_hidden_items"
	SettingKeyUserSidebarHiddenItems  = "user_sidebar_hidden_items"
)

var (
	lockedAdminSidebarPaths = []string{"/admin/settings"}
	lockedUserSidebarPaths  = []string{"/dashboard", "/login"}
)

// normalizeSidebarHiddenItems deduplicates trimmed paths and strips locked entries
// so administrators cannot hide Settings and users cannot cause /dashboard redirect loops.
func normalizeSidebarHiddenItems(items []string, lockedPaths ...string) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, raw := range items {
		item := strings.TrimSpace(raw)
		if item == "" || slices.Contains(lockedPaths, item) || seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}

func NormalizeAdminSidebarHiddenItems(items []string) []string {
	return normalizeSidebarHiddenItems(items, lockedAdminSidebarPaths...)
}

func NormalizeUserSidebarHiddenItems(items []string) []string {
	return normalizeSidebarHiddenItems(items, lockedUserSidebarPaths...)
}

func parseSidebarHiddenItems(raw string, lockedPaths ...string) []string {
	var items []string
	if json.Unmarshal([]byte(raw), &items) != nil || items == nil {
		return []string{}
	}
	return normalizeSidebarHiddenItems(items, lockedPaths...)
}
