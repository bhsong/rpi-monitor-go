package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"

	// proto 패키지 임포트
	pb "my-gomonitor/proto"

	"google.golang.org/grpc"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Prometheus 메트릭 정의 (전역 변수)
var (
		cpuTemp = prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "grpc_rpi_cpu_temp",	
			Help: "CPU Temperature received via gRPC",
		})
		memoryUsage = prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "grpc_rpi_memory_usage",
			Help: "Memory Usage received via gRPC",
		})
)

func init() {
	prometheus.MustRegister(cpuTemp)
	prometheus.MustRegister(memoryUsage)
}

// gRPC 서버 구조체 정의
type server struct {
	pb.UnimplementedMonitorServiceServer
}

// UploadMetric 함수 구현 (proto에 정의한 함수)
// Agent가 이 함수를 호출해서 데이터를 던져줌
func (s *server) UploadMetric(ctx context.Context, in *pb.MetricData) (*pb.UploadResponse, error) {
	log.Printf("받은 데이터 - CPU: %.2f, Mem: %.2f", in.CpuTemp, in.MemoryUsage)

	// Prometheus 메트릭 업데이트
	cpuTemp.Set(in.CpuTemp)
	memoryUsage.Set(in.MemoryUsage)

	// 잘 받았다고 응답
	return &pb.UploadResponse{Success: true, Message: "데이터 수신 완료!"}, nil
}

func main() {
	// --- gRPC 서버 시작 (50051 포트) ---
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("gRPC 리스너 실패: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterMonitorServiceServer(grpcServer, &server{})

	// gRPC는 블로킹되므로 고루틴으로 별도 실행
	go func() {
		fmt.Println("gRPC 서버 시작 (Port: 50051)")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC 서버 에러: %v", err)
		}
	}()

	// --- Prometheus HTTP 서버 시작 (2112 포트) ---
	http.Handle("/metrics", promhttp.Handler())

	fmt.Println("메트릭 서버 시작 (Port: 2112, Path: /metrics)")
	log.Fatal(http.ListenAndServe(":2112", nil))
}