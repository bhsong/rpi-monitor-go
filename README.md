# 🥧 Raspberry Pi Cloud-Native Monitoring System

라즈베리파이의 시스템 리소스(CPU 온도, 메모리 사용량)를 **Go 기반의 마이크로서비스 아키텍처**로 수집하고, **Prometheus & Grafana**로 시각화하는 모니터링 프로젝트입니다.

## 🚀 Architecture
**Agent (gRPC Client)** ➡ **Server (gRPC Server)** ➡ **Prometheus (Pull)** ➡ **Grafana (Dashboard)**

* **Agent:** 라즈베리파이의 `/sys` 및 `/proc` 정보를 실시간 수집하여 gRPC로 전송 (Go Routines 활용 동시성 처리)
* **Server:** 수신된 데이터를 Aggregation하여 Prometheus Metrics Endpoint(`/metrics`) 노출
* **Infrastructure:** Docker Compose를 통한 컨테이너 오케스트레이션 및 데이터 영속성(Persistence) 보장

## 🛠 Tech Stack
* **Language:** Go (Golang)
* **Protocol:** gRPC (Protobuf), HTTP
* **Database:** Prometheus
* **Visualization:** Grafana
* **DevOps:** Docker, Docker Compose, Makefile, Cron (Automation)

## 📂 Directory Structure
```text
.
├── agent/              # 모니터링 에이전트 소스코드 (gRPC Client)
├── server/             # 중계 서버 소스코드 (gRPC Server + HTTP Exporter)
├── proto/              # Protocol Buffers 정의 및 생성된 Go 코드
├── prometheus.yml      # Prometheus 설정 파일
├── docker-compose.yml  # 전체 서비스 실행 설정
├── Dockerfile.agent    # Agent 이미지 빌드 설정
├── Dockerfile.server   # Server 이미지 빌드 설정
├── Makefile            # 통합 실행 명령어
└── README.md
```

## ⚡ How to Run

### 1. Prerequisites
* Docker & Docker Compose installed
* Raspberry Pi (or Linux environment)

### 2. Setup
```bash
# 레포지토리 클론
git clone https://github.com/bhsong/rpi-monitor-go
cd rpi-monitor

# 환경 변수 파일 생성 (Grafana 비밀번호 설정)
echo "GRAFANA_PWD=[YOUR_PASSWORD]" > .env
```

### 3. Start
```bash
# Makefile을 이용한 간편 실행
make up
```
모든 컨테이너가 빌드되고 실행됩니다.

### 4. Access
* **Grafana Dashboard:** `http://localhost:3000` (ID: admin / PW: .env 설정값)
* **Prometheus:** `http://localhost:9090`
* **Server Metrics:** `http://localhost:2112/metrics`

## 🔄 Automation (Cron)
매일 아침 08:00에 켜지고, 밤 22:00에 자동으로 꺼지도록 설정 가능합니다.

```bash
# crontab -e
0 8 * * * cd /path/to/project && /usr/bin/docker compose up -d
0 22 * * * cd /path/to/project && /usr/bin/docker compose down
```