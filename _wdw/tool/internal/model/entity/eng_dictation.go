// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngDictation is the golang structure for table eng_dictation.
type EngDictation struct {
	StartTime string  `json:"start_time" orm:"startTime" ` //
	Range     string  `json:"range"      orm:"range"     ` // 听写范围
	Right     string  `json:"right"      orm:"right"     ` //
	Err       string  `json:"err"        orm:"err"       ` //
	Zql       float64 `json:"zql"        orm:"zql"       ` // 正确率
}
