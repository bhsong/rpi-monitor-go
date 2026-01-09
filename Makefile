# .PHONY는 파일 이름과 명령어 이름이 겹칠 떄 충돌 방지하는 관습
.PHONY: up down logs ps restart proto

# 1. 실행 (백그라운드)
up:
	docker compose up -d

# 2. 종료 (컨테이너 삭제)
down:
	docker compose down

# 3. 로그 보기 (실시간)
logs:
	docker compose logs -f

# 4. 상태 확인
ps:
	docker compose ps

# 5. 재시작 (설정 바꾸고 적용할 때 유용)
restart:
	docker compose down && docker compose up -d

# 6. 빌드
build:
	docker compose up --build -d

# gRPC 코드 생성 (proto 폴더의 내용을 Go 코드로 변환)
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
	--go-grpc_out=. --go-grpc_opt=paths=source_relative \
	proto/monitor.proto