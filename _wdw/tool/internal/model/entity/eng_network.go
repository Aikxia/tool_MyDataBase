// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngNetwork is the golang structure for table eng_network.
type EngNetwork struct {
	Id               int    `json:"id"                 orm:"id"                 ` //
	Idea             string `json:"idea"               orm:"idea"               ` // 单词或中文知识点
	Inputs           string `json:"inputs"             orm:"inputs"             ` //
	Group            string `json:"group"              orm:"group"              ` //
	Distinction      string `json:"distinction"        orm:"distinction"        ` //
	Group1           string `json:"group_1"            orm:"group1"             ` //
	Distinction1     string `json:"distinction_1"      orm:"distinction1"       ` //
	Group2           string `json:"group_2"            orm:"group2"             ` //
	Distinction2     string `json:"distinction_2"      orm:"distinction2"       ` //
	OtherGroup       string `json:"other_group"        orm:"otherGroup"         ` //
	OtherDistinction string `json:"other_distinction"  orm:"otherDistinction"   ` //
	SimilarPhonetic  string `json:"similar_phonetic"   orm:"similarPhonetic"    ` // 发音一样或者很接近的词
	SimilarSpelling  string `json:"similar_spelling"   orm:"similarSpelling"    ` // 形近区分
	Synonym          string `json:"synonym"            orm:"synonym"            ` // 近义以及区分
	Collections      string `json:"collections"        orm:"collections"        ` // 组词
	Association      string `json:"association"        orm:"association"        ` // 联想，连接旧知识点
	Output           string `json:"output"             orm:"output"             ` // 输出
	CompressAndTeach string `json:"compress_and_teach" orm:"compressAndTeach"   ` // 压缩知识点, 教别人这个知识点时我会说
	TransInENG       string `json:"trans_in_eng"       orm:"transInENG"         ` // 自己用英语描述这个知识点
	Summary          string `json:"summary"            orm:"summary"            ` // 总结
	Forecast         string `json:"forecast"           orm:"forecast"           ` // 预测会在哪里出错,比如是发音还是语法
	Custom           string `json:"custom"             orm:"custom"             ` // 符合习俗和习惯
	Netspeak         string `json:"netspeak"           orm:"netspeak"           ` // 网络用语
	FirstMeetingDate string `json:"first_meeting_date" orm:"first_meeting_date" ` //
	QA               string `json:"qa"                 orm:"QA"                 ` // 提问和找到的答案
	Other            string `json:"other"              orm:"other"              ` //
	Level            int    `json:"level"              orm:"level"              ` // 级别数字越小越花时间了解
}
