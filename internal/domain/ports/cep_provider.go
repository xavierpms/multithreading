package ports

import (
	"context"

	"github.com/xavierpms/multithreading/internal/domain/model"
)

type CEPProvider interface {
	FindByCEP(ctx context.Context, cep string) (*model.Address, error)
}
