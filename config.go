package main

import (
	"errors"
	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"
	"os"
	"strconv"
	"strings"
)

// Config 는 전체 설정을 담는 구조체입니다.
type Config struct {
	Telegram TelegramConfig `mapstructure:"telegram"`
	News     NewsConfig     `mapstructure:"news"`
}

// TelegramConfig 는 텔레그램 관련 설정을 담습니다.
type TelegramConfig struct {
	DelaySeconds int `mapstructure:"delay_seconds"`
}

// NewsConfig 는 뉴스 검색 및 저장 관련 설정을 담습니다.
type NewsConfig struct {
	QueryList           []string `mapstructure:"query_list"`
	TimeWindowHours     int      `mapstructure:"time_window_hours"`
	PullIntervalSeconds int      `mapstructure:"pull_interval_seconds"`
}

// LoadConfig reads only the public, editable settings.
func LoadConfig(path string) (Config, error) {
	var cfg Config
	f, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer f.Close()
	v := viper.New()
	v.SetConfigType("yaml")
	if err = v.ReadConfig(f); err != nil {
		return cfg, err
	}
	if err = v.Unmarshal(&cfg, func(d *mapstructure.DecoderConfig) { d.ErrorUnused = true; d.ErrorUnset = true }); err != nil {
		return cfg, err
	}
	if len(cfg.News.QueryList) == 0 || cfg.News.PullIntervalSeconds < 1 || cfg.News.TimeWindowHours < 1 || cfg.Telegram.DelaySeconds < 0 {
		return cfg, errors.New("invalid settings")
	}
	for _, q := range cfg.News.QueryList {
		if strings.TrimSpace(q) == "" {
			return cfg, errors.New("empty query")
		}
	}
	return cfg, nil
}

func parseChatIDs(raw string) ([]string, error) {
	var ids []string
	seen := map[int64]bool{}
	for _, s := range strings.Split(raw, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err != nil || id == 0 {
			return nil, errors.New("TELEGRAM_CHAT_IDS에 쉼표로 구분한 숫자 ID를 입력하세요")
		}
		if !seen[id] {
			ids = append(ids, strconv.FormatInt(id, 10))
			seen[id] = true
		}
	}
	return ids, nil
}
