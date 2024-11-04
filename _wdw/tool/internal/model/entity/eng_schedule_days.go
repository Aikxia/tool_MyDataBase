// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngScheduleDays is the golang structure for table eng_schedule_days.
type EngScheduleDays struct {
	Id               int    `json:"id"                orm:"id"               ` //
	LinkDate         string `json:"link_date"         orm:"link_date"        ` //
	Day1             string `json:"day_1"             orm:"day1"             ` //
	Day2             string `json:"day_2"             orm:"day2"             ` //
	Day3             string `json:"day_3"             orm:"day3"             ` //
	Day5             string `json:"day_5"             orm:"day5"             ` //
	Day8             string `json:"day_8"             orm:"day8"             ` //
	Day13            string `json:"day_13"            orm:"day13"            ` //
	Day21            string `json:"day_21"            orm:"day21"            ` //
	Words            string `json:"words"             orm:"words"            ` //
	FlashAssociation string `json:"flash_association" orm:"flashAssociation" ` // 背单词时联想到的中文含义但是就是想不起来对应的英文
	Sentences        string `json:"sentences"         orm:"sentences"        ` // 方便记忆这些词的组句
}
