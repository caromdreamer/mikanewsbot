package sheet

import (
	"os"
	"testing"
	"time"
)

func TestInsertNewsAtomic(t *testing.T) {
	spreadsheetID := os.Getenv("TEST_NEWS_SPREADSHEET_ID")
	if spreadsheetID == "" {
		t.Skip("requires a dedicated test sheet")
	}
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	item := NewsItem{
		Date:    time.Now().In(time.Local).Format("2006/01/02 15:04"),
		Subject: "&quot;블록체인도 외부 검증&quot;...XPLA, ISAE 3000 인증 2년 연속 획득",
		URL:     "https://www.digitaltoday.co.kr/news/articleView.html?idxno=561052",
	}

	if err := InsertNewsAtomic(spreadsheetID, item); err != nil {
		t.Fatalf("InsertNewsAtomic 실패: %v", err)
	}
}
