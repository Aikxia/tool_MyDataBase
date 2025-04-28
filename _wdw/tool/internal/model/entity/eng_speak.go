// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngSpeak is the golang structure for table eng_speak.
type EngSpeak struct {
	Id           int    `json:"id"             orm:"id"           ` //
	Conversation string `json:"conversation"   orm:"conversation" ` //
	Accumulation string `json:"accumulation"   orm:"accumulation" ` // 知识点积累
	MyExpression string `json:"my_expression"  orm:"myExpression" ` // 想到但是表达不出来的话
	Sentence     string `json:"sentence"       orm:"sentence"     ` // 做题遇到的有价值句子
	Familiarity  int    `json:"familiarity"    orm:"familiarity"  ` //
	Tag          string `json:"tag"            orm:"tag"          ` //
	Tag1         string `json:"tag_1"          orm:"tag1"         ` //
	PieceTableId int    `json:"piece_table_id" orm:"pieceTableId" ` // 对应peice的id
}
