// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngStardictPhonetic is the golang structure for table eng_stardict_phonetic.
type EngStardictPhonetic struct {
	Id       int    `json:"id"       orm:"id"       ` //
	Word     string `json:"word"     orm:"word"     ` //
	Phonetic string `json:"phonetic" orm:"phonetic" ` // stadict最原始的音标，部分被我用网上查出来的覆盖了
}
