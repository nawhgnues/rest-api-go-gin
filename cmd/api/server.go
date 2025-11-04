package main

import (
	"fmt"      // 입출력을 위한 패키지
	"log"      // 로그 메세지를 위한 패키지
	"net/http" // HTTP와 관련된 기능을 위한 패키지
	"time"     // 시간 및 기간 처리를 위한 패키지
)

// main 함수보다 자동으로 먼저 실행되는 함수
func init() {
	fmt.Println("✅ server.go loaded")
}

// 서버 실행 함수
func (app *application) serve() error {
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.port), // 네트워크 주소 지정
		Handler:      app.routes(),                 // 라우터 지정
		IdleTimeout:  time.Minute,                  // 연결이 활성 상태가 아닐 때 유지되는 최대 시간 (1분)
		ReadTimeout:  10 * time.Second,             // 서버가 클라이언트로부터 요청 전체를 읽는 최대 시간 (10초)
		WriteTimeout: 30 * time.Second,             // 서버가 클라이언트에게 응답 전체를 쓰는 최대 시간 (30초)
	}

	log.Printf("Starting server on port %d", app.port) // 로그 출력

	return server.ListenAndServe() // 서버 연결 처리 시작
}
