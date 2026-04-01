package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	app "github.com/azizMavlyanov/pack_order_optimizer/internal/application/pack"
	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"
)

type Handler struct {
	calculateOrder  *app.CalculateOrderUseCase
	getPackSizes    *app.GetPackSizesUseCase
	updatePackSizes *app.UpdatePackSizesUseCase
	addPackSize     *app.AddPackSizeUseCase
	removePackSize  *app.RemovePackSizeUseCase
}

func NewHandler(
	calculateOrder *app.CalculateOrderUseCase,
	getPackSizes *app.GetPackSizesUseCase,
	updatePackSizes *app.UpdatePackSizesUseCase,
	addPackSize *app.AddPackSizeUseCase,
	removePackSize *app.RemovePackSizeUseCase,
) *Handler {
	return &Handler{
		calculateOrder:  calculateOrder,
		getPackSizes:    getPackSizes,
		updatePackSizes: updatePackSizes,
		addPackSize:     addPackSize,
		removePackSize:  removePackSize,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *Handler) GetPackSizes(w http.ResponseWriter, r *http.Request) {
	out, err := h.getPackSizes.Execute(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, PackSizesResponse{
		PackSizes: out.PackSizes,
	})
}

func (h *Handler) UpdatePackSizes(w http.ResponseWriter, r *http.Request) {
	var req UpdatePackSizesRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	out, err := h.updatePackSizes.Execute(r.Context(), app.UpdatePackSizesInput{
		PackSizes: req.PackSizes,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, PackSizesResponse{
		PackSizes: out.PackSizes,
	})
}

func (h *Handler) AddPackSize(w http.ResponseWriter, r *http.Request) {
	var req AddPackSizeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	out, err := h.addPackSize.Execute(r.Context(), app.AddPackSizeInput{
		Size: req.Size,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, PackSizesResponse{
		PackSizes: out.PackSizes,
	})
}

func (h *Handler) RemovePackSize(w http.ResponseWriter, r *http.Request) {
	rawSize := chi.URLParam(r, "size")
	if rawSize == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "missing pack size",
		})
		return
	}

	size, err := strconv.Atoi(rawSize)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid pack size path parameter",
		})
		return
	}

	out, err := h.removePackSize.Execute(r.Context(), app.RemovePackSizeInput{
		Size: size,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, PackSizesResponse{
		PackSizes: out.PackSizes,
	})
}

func (h *Handler) CalculateOrder(w http.ResponseWriter, r *http.Request) {
	var req CalculateOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	out, err := h.calculateOrder.Execute(r.Context(), app.CalculateOrderInput{
		Items: req.Items,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	breakdown := make([]PackBreakdownItemResponse, 0, len(out.Breakdown))
	for _, item := range out.Breakdown {
		breakdown = append(breakdown, PackBreakdownItemResponse{
			Size:     item.Size,
			Quantity: item.Quantity,
		})
	}

	writeJSON(w, http.StatusOK, CalculateOrderResponse{
		RequestedItems:    out.RequestedItems,
		TotalItemsShipped: out.TotalItemsShipped,
		Overfill:          out.Overfill,
		TotalPacks:        out.TotalPacks,
		Breakdown:         breakdown,
	})
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidPackSize),
		errors.Is(err, domain.ErrDuplicatePackSize),
		errors.Is(err, domain.ErrInvalidOrderQuantity),
		errors.Is(err, domain.ErrNoPackSizes):
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrPackSizeNotFound):
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrNoSolutionFound):
		writeJSON(w, http.StatusUnprocessableEntity, ErrorResponse{Error: err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal server error",
		})
	}
}
