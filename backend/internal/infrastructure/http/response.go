package http

type ErrorResponse struct {
	Error string `json:"error"`
}

type PackBreakdownItemResponse struct {
	Size     int `json:"size"`
	Quantity int `json:"quantity"`
}

type CalculateOrderResponse struct {
	RequestedItems    int                         `json:"requested_items"`
	TotalItemsShipped int                         `json:"total_items_shipped"`
	Overfill          int                         `json:"overfill"`
	TotalPacks        int                         `json:"total_packs"`
	Breakdown         []PackBreakdownItemResponse `json:"breakdown"`
}

type PackSizesResponse struct {
	PackSizes []int `json:"pack_sizes"`
}
