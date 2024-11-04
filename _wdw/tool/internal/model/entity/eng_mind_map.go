// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngMindMap is the golang structure for table eng_mind_map.
type EngMindMap struct {
	Id                int    `json:"id"                 orm:"id"                 ` //
	ChineseExpression string `json:"chinese_expression" orm:"chineseExpression"  ` // 中文表达
	Collections       string `json:"collections"        orm:"collections"        ` // 组词
	Words             string `json:"words"              orm:"words"              ` // 句子或组词中需要注意的单词
	Association       string `json:"association"        orm:"association"        ` // 联想
	Sentences         string `json:"sentences"          orm:"sentences"          ` // 句子
	Grammer           string `json:"grammer"            orm:"grammer"            ` // 1=需要注意语法
	Imitation         string `json:"imitation"          orm:"imitation"          ` // 举一反三
	Familiarity       int    `json:"familiarity"        orm:"familiarity"        ` // 熟悉度
	SenseGroup        string `json:"sense_group"        orm:"sense_group"        ` //
	SenseGroup1       string `json:"sense_group_1"      orm:"sense_group_1"      ` //
	SenseGroup2       string `json:"sense_group_2"      orm:"sense_group_2"      ` //
	SenseGroup2Desc   string `json:"sense_group_2_desc" orm:"sense_group_2_desc" ` //
	FirstMeetingDate  string `json:"first_meeting_date" orm:"first_meeting_date" ` //
}
