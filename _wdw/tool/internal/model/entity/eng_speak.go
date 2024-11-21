// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngSpeak is the golang structure for table eng_speak.
type EngSpeak struct {
	Id           int    `json:"id"             orm:"id"           ` //
	Conversation string `json:"conversation"   orm:"conversation" ` //
	Familiarity  int    `json:"familiarity"    orm:"familiarity"  ` //
	Tag          string `json:"tag"            orm:"tag"          ` //
	Tag1         string `json:"tag_1"          orm:"tag1"         ` //
	PieceTableId int    `json:"piece_table_id" orm:"pieceTableId" ` // 对应peice的id
}
