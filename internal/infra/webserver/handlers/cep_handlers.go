package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/xavierpms/multithreading/internal/application/usecase"
	cepshared "github.com/xavierpms/multithreading/internal/shared/cep"
)

type CEPHandler struct {
	findFastestCEP *usecase.FindFastestCEPUseCase
}

func NewCEPHandler(findFastestCEP *usecase.FindFastestCEPUseCase) *CEPHandler {
	return &CEPHandler{findFastestCEP: findFastestCEP}
}

func (h *CEPHandler) BuscaCepHandler(w http.ResponseWriter, r *http.Request) {
	cepParam := chi.URLParam(r, "cep")
	cep, err := h.findFastestCEP.Execute(r.Context(), cepParam)
	if err != nil {
		switch {
		case errors.Is(err, cepshared.ErrInvalidCEP):
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, usecase.ErrProviderTimeout):
			w.WriteHeader(http.StatusGatewayTimeout)
		default:
			w.WriteHeader(http.StatusBadGateway)
		}

		log.Printf("Erro ao buscar o cep: %s", err)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(cep)

}
