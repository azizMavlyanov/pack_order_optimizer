package http

type CalculateOrderRequest struct {
	Items int `json:"items"`
}

type UpdatePackSizesRequest struct {
	PackSizes []int `json:"pack_sizes"`
}

type AddPackSizeRequest struct {
	Size int `json:"size"`
}
