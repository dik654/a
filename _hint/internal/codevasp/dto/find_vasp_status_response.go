package dto

type FindVaspStatusResponse struct {
	Result         string `json:"result"`
	VaspEntityID   string `json:"vaspEntityId"`
	RequestID      string `json:"requestId"`
	AnalysisResult []struct {
		EntityID string `json:"entityId"`
		Result   string `json:"result"`
	} `json:"analysisResult"`
}
