package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strconv"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"github.com/joho/godotenv"

	"github.com/hsnks100/mikanewsbot/sheet"
)

const oldNewsFile = "data/old_dandok_list.json"

func loadOldNews() []NewsItem {
	var oldNews []NewsItem
	if _, err := os.Stat(oldNewsFile); err == nil {
		data, err := ioutil.ReadFile(oldNewsFile)
		if err == nil {
			json.Unmarshal(data, &oldNews)
		}
	}
	return oldNews
}

func saveNews(news []NewsItem) {
	data, err := json.Marshal(news)
	if err != nil {
		log.Printf("뉴스 목록 저장 중 오류: %v", err)
		return
	}
	ioutil.WriteFile(oldNewsFile, data, 0644)
}

func filterNewNews(oldNews, fetchedNews []NewsItem) []NewsItem {
	oldTitles := make(map[string]bool)
	for _, news := range oldNews {
		oldTitles[news.Link+news.Title] = true
	}
	var newNews []NewsItem
	for _, news := range fetchedNews {
		if !oldTitles[news.Link+news.Title] {
			newNews = append(newNews, news)
		}
	}
	return newNews
}

func main() {
	checkPublic := flag.Bool("check-public", false, "validate config.yaml without credentials or network calls")
	check := flag.Bool("check-config", false, "validate settings and secret files without sending messages")
	flag.Parse()
	config, err := LoadConfig("config.yaml")
	if err != nil {
		log.Fatal("config.yaml 형식과 검색어, 조회 주기를 확인하세요")
	}
	if *checkPublic {
		log.Print("공개 설정 확인 완료")
		return
	}
	if err := godotenv.Load("secrets/bot.env"); err != nil && !os.IsNotExist(err) {
		log.Fatal("secrets/bot.env 파일을 확인하세요")
	}
	chatIDs, err := parseChatIDs(os.Getenv("TELEGRAM_CHAT_IDS"))
	if err != nil {
		log.Fatal(err)
	}
	clientID := os.Getenv("NAVER_CLIENT_ID")
	if clientID == "" {
		log.Fatal("NAVER_CLIENT_ID 환경변수가 설정되어 있지 않습니다.")
	}
	clientSecret := os.Getenv("NAVER_CLIENT_SECRET")
	if clientSecret == "" {
		log.Fatal("NAVER_CLIENT_SECRET 환경변수가 설정되어 있지 않습니다.")
	}
	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("BOT_TOKEN 환경변수가 설정되어 있지 않습니다.")
	}
	newsSpreadSheetID := os.Getenv("NEWS_SPREADSHEET_ID")
	if newsSpreadSheetID == "" {
		log.Fatal("NEWS_SPREADSHEET_ID 환경변수가 설정되어 있지 않습니다.")
	}
	if err := sheet.ValidateCredentials(); err != nil {
		log.Fatal("secrets/credentials.json 서비스 계정 키를 확인하세요")
	}
	if *check {
		log.Print("실행 설정 확인 완료 (외부 연결 생략)")
		return
	}
	// 텔레그램 Notifier 초기화
	notifier, err := NewNotifier(botToken, chatIDs, config.Telegram.DelaySeconds)
	if err != nil {
		log.Fatal("텔레그램 봇 초기화 실패")
	}
	log.Printf("Authorized on account %s", notifier.Bot.Self.UserName)

	// 시작 시 검색어 목록 전송
	for _, chatIDStr := range notifier.ChatIDList {
		chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
		if err != nil {
			log.Print("수신방 ID 형식 오류")
			continue
		}
		startMsg := tgbotapi.NewMessage(chatID, "미니미 검색어 목록입니다:")
		startMsg.ParseMode = "HTML"
		notifier.Bot.Send(startMsg)
		for _, query := range config.News.QueryList {
			qMsg := tgbotapi.NewMessage(chatID, query)
			qMsg.ParseMode = "HTML"
			notifier.Bot.Send(qMsg)
		}
	}

	for {
		// 기존 뉴스 불러오기 및 최근 뉴스만 필터링
		oldNews := FilterRecentNews(loadOldNews())

		// 뉴스 데이터 가져오기
		fetchedNews, err := GetNewsList(clientID, clientSecret, config.News.QueryList, config.News.TimeWindowHours)
		if err != nil {
			errMsg := fmt.Sprintf("뉴스 검색 중 예외 발생: %v", err)
			log.Println(errMsg)
			notifier.SendMessage(errMsg)
		}

		// 새로운 뉴스 항목 선별
		newNews := filterNewNews(oldNews, fetchedNews)
		log.Printf("새로운 뉴스 %d개 검색", len(newNews))

		// 새로운 뉴스가 있을 경우 텔레그램 메시지 전송
		for _, news := range newNews {
			text := fmt.Sprintf("%s\n%s\n\n%s\n\n<a href=\"%s\">기사 링크</a>",
				news.PubDate, news.Title, news.Description, news.Link)
			notifier.SendMessage(text)
			if err := sheet.InsertNewsAtomic(newsSpreadSheetID, sheet.NewsItem{
				Date:    news.PubDate,
				Subject: news.Title,
				Keyword: "keyword",
				URL:     news.Link,
			}); err != nil {
				log.Print("구글 시트 기록 실패")
			}
		}
		// 기존 뉴스 목록 갱신 후 저장
		combinedNews := append(oldNews, newNews...)
		saveNews(combinedNews)
		log.Printf("마지막 갱신: %d", time.Now().Unix())

		time.Sleep(time.Duration(config.News.PullIntervalSeconds) * time.Second)
	}
}
