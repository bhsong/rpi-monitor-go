package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure" // 보안 설정 없이 연결하기 위해 필요

	"github.com/shirou/gopsutil/v3/mem"

	// proto 패키지
	pb "my-gomonitor/proto"
)

func getSysPath() string {
	if path := os.Getenv("HOST_SYS"); path != "" {
		return path
	}
	return "/sys"
}

func getRpiTemp() float64 {
	basePath := getSysPath()
	fullPath := basePath + "/class/thermal/thermal_zone0/temp"

	data, err := os.ReadFile(fullPath)
	if err != nil {
		// 에러나면 0.0 반환
		return 0.0
	}

	tempStr := strings.TrimSpace(string(data))
	tempInt, err := strconv.ParseFloat(tempStr, 64)
	if err != nil {
		return 0.0
	}
	return tempInt / 1000.0
}

func getMemoryUsage() float64 {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0.0
	}
	return v.UsedPercent
}

// -- Main 함수: gRPC 클라이언트 --
func main() {
	serverAddr := os.Getenv("GRPC_SERVER_ADDR")
	if serverAddr == "" {
		serverAddr = "localhost:50051"
	}
	
	// gRPC 서버에 연결
	// WithTransportCredentials(insecure.NewCredentials()) : SSL/TLS 없이 연결하겠다는 뜻
	conn, err := grpc.NewClient(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("서버 연결 실패: %v", err)
	}
	defer conn.Close()

	// 클라이언트 생성 (Stub라고 부름)
	client := pb.NewMonitorServiceClient(conn)
	fmt.Println("모니터링 에이전트 시작! 서버로 데이터를 보냅니다...")

	// 무한 루프로 데이터 전송
	for {
		// 결과값을 받아올 채널(파이프) 2개 생성
		// float64 데이터를 나르는 파이프
		tempChan := make(chan float64)
		memChan := make(chan float64)

		// CPU 온도 측정 고루틴
		go func() {
			t := getRpiTemp()
			tempChan <- t
		}()

		// 메모리 측정 고루틴
		go func() {
			m := getMemoryUsage()
			memChan <- m
		}()

		// 여기서 두 고루틴이 주는 값을 기다리다가 값을 받음
		cpuTemp := <- tempChan
		memUsage := <- memChan

		// gRPC 함수 호출 (UploadMetric)
		// 1초 타임아웃 컨텍스트 생성 (서버가 1초 안에 응답 안 하면 포기)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)

		_, err := client.UploadMetric(ctx, &pb.MetricData{
			CpuTemp:		cpuTemp,
			MemoryUsage:	memUsage,
			Timestamp:		time.Now().Unix(),
		})

		if err != nil {
			log.Printf("전송 실패: %v", err)
		} else {
			// 성공 로그 (나중에 주석 처리 가능)
			log.Printf("동시 전송 성공! Temp: %.1f, Mem: %1.f", cpuTemp, memUsage)
		}

		cancel()	// 컨텍스트 해제 (메모리 누수 방지)

		// 2초 대기
		time.Sleep(2 * time.Second)
	}
}



