package main

import (
	"database/sql" // 표준 DB 인터페이스
	"log"
	"rest-api-go-gin/internal/database" // 프로젝트 내부의 DB 관련 로직
	"rest-api-go-gin/internal/env"      // 환경 변수 처리 로직

	// Blank Import
	_ "github.com/joho/godotenv/autoload" // 환경 변수 파일 (.env) 자동 로드
	_ "github.com/mattn/go-sqlite3"       // SQLite 드라이버
)

// 애플리케이션 전체의 상태와 설정을 담는 컨테이너 역할
type application struct {
	port      int             // 서버 포트 번호
	jwtSecret string          // JWT 서명에 사용할 비밀 키
	models    database.Models // 데이터 모델 캡슐화한 객체
}

func main() {
	db, err := sql.Open("sqlite3", "./data.db") // SQLite 드라이버 사용해 DB 파일 연결
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close() // 함수 종료 전 DB연결 닫아 리소스 누수 방지

	models := database.NewModels(db) // 연결된 DB 인스턴스를 사용하여 데이터 모델들을 초기화
	app := &application{
		port:      env.GetEnvInt("PORT", 8000),
		jwtSecret: env.GetEnvString("JWT_SECRET", "defaut-secret-1234567"),
		models:    models,
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}
}
