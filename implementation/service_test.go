package implementation

import (
	"context"
	"testing"

	"example.com/car-service/car"
	"example.com/car-service/repository"
	"github.com/go-kit/log"
)

func TestMarkSold(t *testing.T) {
	ctx := context.Background()
	service := NewService(repository.NewMemoryRepository(), log.NewNopLogger())

	id, err := service.Create(ctx, car.Car{Brand: "Lada", Model: "Vesta"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.MarkSold(ctx, id); err != nil {
		t.Fatal(err)
	}
	result, err := service.GetByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Sold {
		t.Fatal("expected the car to be marked as sold")
	}
}

func BenchmarkGetByID(b *testing.B) {
	ctx := context.Background()
	service := NewService(repository.NewMemoryRepository(), log.NewNopLogger())

	id, err := service.Create(ctx, car.Car{Brand: "Lada", Model: "Vesta"})
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := service.GetByID(ctx, id); err != nil {
			b.Fatal(err)
		}
	}
}
