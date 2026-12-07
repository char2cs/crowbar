package browser_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTabs_ListsOnlyTheTabsOfTheThread(t *testing.T) {
	tests := []struct {
		name     string
		threadID string
		want     string
	}{
		{
			name:     "a thread with a tab",
			threadID: "chatA",
			want:     `[{"id":"mine","chatId":"chatA","url":"https://x.test/mine"}]`,
		},
		{
			name:     "a thread with no tabs",
			threadID: "chatC",
			want:     `[]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bridge := newBridge()
			attached, _ := attach(bridge)
			attached.Receive(tabsFrame(t, "mine", "chatA", "theirs", "chatB"))

			require.JSONEq(t, tc.want, string(bridge.Tabs(tc.threadID)))
		})
	}
}

func TestTabs_InventoryIsReplacedWholesale(t *testing.T) {
	bridge := newBridge()
	attached, _ := attach(bridge)
	attached.Receive(tabsFrame(t, "a", "chat1", "b", "chat1"))
	attached.Receive(tabsFrame(t, "b", "chat1"))

	require.JSONEq(t, `[{"id":"b","chatId":"chat1","url":"https://x.test/b"}]`, string(bridge.Tabs("chat1")))
}
