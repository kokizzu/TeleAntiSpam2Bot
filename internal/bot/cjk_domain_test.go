package bot

import (
	"reflect"
	"testing"
	"time"
)

func TestEvaluateMessageCJKDomainSpam(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, text := range []string{"佛.cc", "佛 . cc", "佛。cc", "https://佛.cc", "佛123.COM", "佛.cc/watch"} {
		for _, joined := range []time.Time{now.Add(-time.Hour), {}} {
			t.Run(text+joined.String(), func(t *testing.T) {
				decision := EvaluateMessage(testConfig(), HistoryView{MessageCount: 1, JoinedAt: joined}, MessageEvent{
					MessageID: 73694, Text: text, At: now, Now: now,
				})
				if !decision.Moderate || !decision.BanUser || decision.Reason != "cjk-domain-spam" || !reflect.DeepEqual(decision.DeleteMessageIDs, []int{73694}) {
					t.Fatalf("expected domain spam ban and deletion, got %#v", decision)
				}
			})
		}
	}
}

func TestEvaluateMessageCJKDomainGuards(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, tc := range []struct {
		name, text string
		count      int
		at         time.Time
	}{
		{"single Han character", "佛", 1, now},
		{"ordinary domain", "pkg.go.dev", 1, now},
		{"Go source filename", "佛.go", 1, now},
		{"domain discussion", "How does Go resolve 佛.cc?", 1, now},
		{"Chinese greeting", "你好", 1, now},
		{"trusted sender", "佛.cc", 10, now},
		{"old message", "佛.cc", 1, now.Add(-25 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decision := EvaluateMessage(testConfig(), HistoryView{MessageCount: tc.count}, MessageEvent{MessageID: 1, Text: tc.text, At: tc.at, Now: now})
			if decision.Moderate {
				t.Fatalf("expected message to be allowed, got %#v", decision)
			}
		})
	}
}
