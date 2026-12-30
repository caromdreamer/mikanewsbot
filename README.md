# 미카뉴스봇

네이버 뉴스 검색 결과를 텔레그램으로 보냅니다. 이 `develop` 브랜치는 구글 시트에도 기록합니다.

## 설정과 실행

1. `config.yaml`에서 검색어와 조회 주기를 확인합니다. 현재 15개 키워드가 `|`로 연결된 **한 개의 검색식**입니다. `query_list`의 각 줄마다 검색 API를 한 번 호출하고, 처리가 끝나면 `pull_interval_seconds`만큼 기다립니다. 기본 대기 시간은 30초입니다. 봇을 시작하거나 재시작할 때 검색어 목록을 텔레그램으로 전송하지 않습니다.
2. `secrets` 폴더를 만들고 `bot.env.example`을 `secrets/bot.env`로 복사합니다. 텔레그램 토큰 `BOT_TOKEN`, 네이버 검색 API의 `NAVER_CLIENT_ID`와 `NAVER_CLIENT_SECRET`, 수신방 `TELEGRAM_CHAT_IDS`를 입력합니다. 여러 방은 `-1001234567890,123456`처럼 쉼표로 구분합니다. 같은 이름의 환경변수가 우선합니다.
3. `NEWS_SPREADSHEET_ID`를 채우고 구글 서비스 계정 키를 `secrets/credentials.json`에 둡니다. 서비스 계정에 문서 편집 권한이 필요합니다. `News` 탭에 기록하며 수식은 `매체 리스트`와 `키워드 목록` 탭을 참조합니다.

```sh
docker compose config --quiet
docker compose up -d --build newsbot
docker compose logs --tail 30 newsbot
```

- 시작 즉시 설정된 모든 방에 검색어가 전송됩니다. 개발할 때는 테스트용 방과 별도 데이터 폴더를 사용하세요. 같은 운영 봇을 두 개 실행하면 중복 발송될 수 있습니다.
- 설정을 바꾼 뒤 `docker compose up -d --force-recreate newsbot`으로 다시 읽습니다. 별도 비공개 폴더를 쓰려면 `MIKANEWS_SECRETS_DIR`에 절대 경로를 지정합니다. 폴더와 `config.yaml`은 읽기 전용으로 연결됩니다.
- `data/old_dandok_list.json`은 중복 발송 방지 기록입니다. 이전할 때 유지하세요. 인증 파일, 수신방 ID, 전송 기록은 커밋하지 마세요.
- 기존 설치에서는 업데이트 전에 `.env`의 인증값과 예전 `telegram.chat_ids`를 `secrets/bot.env`에 옮기고 공개 YAML에서 `chat_ids`를 제거하세요. 기존 `sheet/credentials.json`도 먼저 백업하세요. 업데이트로 기존 경로의 추적 파일이 삭제됩니다. 이전 방식으로 빌드한 이미지에는 비밀값이 포함될 수 있습니다.

## 설정 화면을 추가할 때

`LoadConfig`는 공개 YAML만 읽고 검증합니다. 화면에는 `news.query_list`와 `news.pull_interval_seconds`만 노출하고 빈 검색어와 0 이하 주기를 거부하세요. `telegram.chat_ids` 같은 미등록 필드는 거부됩니다. 현재 설정은 시작 시 한 번만 읽습니다. 재시작 없이 적용하려면 조회 주기 경계에서 새 파일을 검증하고 실패하면 직전 설정을 유지하도록 구현하세요. 파일을 원자적으로 교체할 때는 설정 디렉터리를 통째로 마운트하세요.

`go test ./...`로 공개 설정과 수신방 파서를 검사합니다. 시트 쓰기 테스트는 `TEST_NEWS_SPREADSHEET_ID`를 명시하면 실제 행을 추가합니다. 테스트 전용 시트를 사용하세요.

## 배포 전 검사

Docker 빌드 중 공개 YAML 검증이 실패하면 새 이미지 생성을 중단합니다. 실행에 필요한 파일과 변수까지 검사하려면 아래 명령을 사용하세요. 메시지 전송이나 시트 쓰기는 발생하지 않습니다. 토큰 유효성과 외부 권한은 별도 확인이 필요합니다.

~~~sh
docker compose build newsbot
docker compose run --rm --no-deps newsbot --check-config
~~~
