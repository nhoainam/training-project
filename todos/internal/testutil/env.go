package testutil

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/joho/godotenv"
)

type TestEnv struct {
	DBHost string
	DBPort int
	DBUser string
	DBPass string
	DBName string
}

func LoadEnv() *TestEnv {
	_, currentFilename, _, ok := runtime.Caller(0)
	if ok {
		envPath := filepath.Join(filepath.Dir(currentFilename), "../../.env")
		if err := godotenv.Load(envPath); err != nil {
			log.Println("Không tìm thấy file .env từ", envPath, err)
		}
	} else {
		// Fallback
		if err := godotenv.Load("../../../.env"); err != nil {
			log.Println("Không tìm thấy file .env, sẽ tiếp tục đọc từ biến môi trường hiện tại của hệ thống")
		}
	}

	// 2. Chuyển đổi kiểu dữ liệu cho DB_PORT từ string sang int
	portStr := os.Getenv("DB_PORT")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		// Nếu không có DB_PORT hoặc không phải là số, gán mặc định là 0 hoặc cổng bạn muốn
		port = 0
	}

	// 3. Tự map dữ liệu vào struct bằng os.Getenv()
	return &TestEnv{
		DBHost: os.Getenv("DB_HOST"),
		DBPort: port,
		DBUser: os.Getenv("DB_USER"),
		DBPass: os.Getenv("DB_PASSWORD"),
		DBName: os.Getenv("DB_NAME"),
	}
}
