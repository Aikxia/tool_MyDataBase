// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngReading is the golang structure for table eng_reading.
type EngReading struct {
	Id           int    `json:"id"             orm:"id"           ` //
	Article      string `json:"article"        orm:"article"      ` //
	Question     string `json:"question"       orm:"question"     ` //
	Anwser       string `json:"anwser"         orm:"anwser"       ` //
	Question1    string `json:"question_1"     orm:"question1"    ` //
	Anwser1      string `json:"anwser_1"       orm:"anwser1"      ` //
	Question2    string `json:"question_2"     orm:"question2"    ` //
	Anwser2      string `json:"anwser_2"       orm:"anwser2"      ` //
	Question3    string `json:"question_3"     orm:"question3"    ` //
	Anwser3      string `json:"anwser_3"       orm:"anwser3"      ` //
	Question4    string `json:"question_4"     orm:"question4"    ` //
	Anwser4      string `json:"anwser_4"       orm:"anwser4"      ` //
	Question5    string `json:"question_5"     orm:"question5"    ` //
	Anwser5      string `json:"anwser_5"       orm:"anwser5"      ` //
	Tag          string `json:"tag"            orm:"tag"          ` //
	PieceTableId int    `json:"piece_table_id" orm:"pieceTableId" ` // 对应peice的id
}
