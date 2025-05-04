// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngTbWords is the golang structure for table eng_tb_words.
type EngTbWords struct {
	Id              int    `json:"id"               orm:"id"               ` //
	Word            string `json:"word"             orm:"word"             ` // 单词
	EnPronunciation string `json:"en_pronunciation" orm:"en_pronunciation" ` // 英式发音
	UsPronunciation string `json:"us_pronunciation" orm:"us_pronunciation" ` // 美式发音
	Desc            string `json:"desc"             orm:"desc"             ` // 解释
}
