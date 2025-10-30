package requests

type IDParamRequest struct {
	ID uint `param:"id" binding:"required"`
}

type UUIDParamRequest struct {
	ID string `param:"id" binding:"required,uuid"` // Adjusted for UUID
}

type DaysParamRequest struct {
	Days uint `param:"days" binding:"required"`
}
