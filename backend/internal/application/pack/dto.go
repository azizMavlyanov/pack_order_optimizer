package pack

type CalculateOrderInput struct {
	Items int `json:"items"`
}

type PackBreakdownItemDTO struct {
	Size     int `json:"size"`
	Quantity int `json:"quantity"`
}

type CalculateOrderOutput struct {
	RequestedItems    int                    `json:"requested_items"`
	TotalItemsShipped int                    `json:"total_items_shipped"`
	Overfill          int                    `json:"overfill"`
	TotalPacks        int                    `json:"total_packs"`
	Breakdown         []PackBreakdownItemDTO `json:"breakdown"`
}

type GetPackSizesOutput struct {
	PackSizes []int `json:"pack_sizes"`
}

type UpdatePackSizesInput struct {
	PackSizes []int `json:"pack_sizes"`
}

type UpdatePackSizesOutput struct {
	PackSizes []int `json:"pack_sizes"`
}

type AddPackSizeInput struct {
	Size int `json:"size"`
}

type AddPackSizeOutput struct {
	PackSizes []int `json:"pack_sizes"`
}

type RemovePackSizeInput struct {
	Size int `json:"size"`
}

type RemovePackSizeOutput struct {
	PackSizes []int `json:"pack_sizes"`
}
