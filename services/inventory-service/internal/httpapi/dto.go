package httpapi

type warehouseReq struct {
	Code              string `json:"code"`
	Name              string `json:"name"`
	OrganizationRefID string `json:"organizationRefId,omitempty"`
}

type warehouseDTO struct {
	ID                string `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	OrganizationRefID string `json:"organizationRefId"`
	RowVersion        int32  `json:"rowVersion"`
}

type stockBalanceDTO struct {
	ID           string `json:"id"`
	WarehouseID  string `json:"warehouseId"`
	ItemID       string `json:"itemId"`
	OnHandQty    string `json:"onHandQty"`
	ReservedQty  string `json:"reservedQty"`
	AvailableQty string `json:"availableQty"`
	AvgCost      string `json:"avgCost"`
	RowVersion   int32  `json:"rowVersion"`
}

type stockMovementReq struct {
	MovementDate      string `json:"movementDate,omitempty"`
	WarehouseID       string `json:"warehouseId"`
	ItemID            string `json:"itemId"`
	MovementType      string `json:"movementType"`
	Quantity          string `json:"quantity"`
	UnitCost          string `json:"unitCost,omitempty"`
	SourceDocumentRef string `json:"sourceDocumentRef,omitempty"`
}

type stockMovementDTO struct {
	ID                string `json:"id"`
	MovementDate      string `json:"movementDate"`
	WarehouseID       string `json:"warehouseId,omitempty"`
	ItemID            string `json:"itemId,omitempty"`
	MovementType      string `json:"movementType,omitempty"`
	Quantity          string `json:"quantity,omitempty"`
	SourceDocumentRef string `json:"sourceDocumentRef,omitempty"`
	RowVersion        int32  `json:"rowVersion"`
}

type reservationReq struct {
	ItemID        string `json:"itemId"`
	WarehouseID   string `json:"warehouseId"`
	ReservedQty   string `json:"reservedQty"`
	SalesOrderRef string `json:"salesOrderRef,omitempty"`
}

type reservationDTO struct {
	ID            string `json:"id"`
	ItemID        string `json:"itemId,omitempty"`
	WarehouseID   string `json:"warehouseId,omitempty"`
	ReservedQty   string `json:"reservedQty,omitempty"`
	SalesOrderRef string `json:"salesOrderRef,omitempty"`
	Status        string `json:"status,omitempty"`
	RowVersion    int32  `json:"rowVersion"`
}
