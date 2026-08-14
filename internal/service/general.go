package service

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/nesrucodex/mongodb/internal/db"
	"github.com/nesrucodex/mongodb/internal/utils"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type GeneralService struct {
	db *db.DB
}

func NewGeneralService(db *db.DB) *GeneralService {
	return &GeneralService{db: db}
}

func (s *GeneralService) HealthCheck() map[string]any {
	// check db
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// check db
	err := s.db.Client.Ping(ctx,readpref.Primary())

	// check collections
	usersErr := s.db.Users.FindOne(ctx, bson.M{}).Err()
	todosErr := s.db.Todos.FindOne(ctx, bson.M{}).Err()

	// check host storage
	var gb = uint64(1024*1024*1024)
	vm, err := mem.VirtualMemory()
	if err != nil {
		vm = nil
	}

	// check host cpu
	cpu, err := cpu.Percent(time.Second, false)
	if err != nil {
		cpu = nil
	}

	return map[string]any{
		"status": "ok",
		"service": "online",
		"databaseConnected": err == nil,
		"usersCollectionConnected": usersErr == nil,
		"todosCollectionConnected": todosErr == nil,
		"RAM_Available": fmt.Sprintf("%dGB", vm.Available/gb),
		"RAM_Used": fmt.Sprintf("%dGB", vm.Used/gb),
		"RAM_Total": fmt.Sprintf("%dGB", vm.Total/gb),
		"CPU_Percent": utils.Map(cpu, func(p float64) string {
			return fmt.Sprintf("%.2f%%", p)
		}),
		"CPU_Cores": runtime.NumCPU(),
	}
}
